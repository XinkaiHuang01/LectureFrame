#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <tesseract/capi.h>

#ifdef _WIN32
#include <fcntl.h>
#include <io.h>
#endif

int main(int argc, char **argv) {
    if (argc != 2) {
        return 2;
    }
#ifdef _WIN32
    _setmode(_fileno(stdin), _O_BINARY);
    _setmode(_fileno(stdout), _O_BINARY);
#endif

    TessBaseAPI *api = TessBaseAPICreate();
    if (api == NULL) {
        return 1;
    }
    if (TessBaseAPIInit3(api, argv[1][0] ? argv[1] : NULL, "eng") != 0) {
        TessBaseAPIDelete(api);
        return 1;
    }
    TessBaseAPISetPageSegMode(api, PSM_SINGLE_LINE);
    TessBaseAPISetVariable(api, "user_defined_dpi", "300");

    const char *whitelists[] = {"", "0123456789/ Slideof第页", "0123456789/"};
    unsigned char *pixels = NULL;
    size_t capacity = 0;
    char request[64];
    int status = 0;
    while (fgets(request, sizeof(request), stdin) != NULL) {
        int width, height, preset;
        if (sscanf(request, "%d %d %d", &width, &height, &preset) != 3 ||
            width < 1 || width > 3000 || height < 1 || height > 1200 ||
            preset < 0 || preset >= (int)(sizeof(whitelists) / sizeof(whitelists[0]))) {
            status = 2;
            break;
        }
        size_t size = (size_t)width * height;
        if (size > capacity) {
            unsigned char *buffer = realloc(pixels, size);
            if (buffer == NULL) {
                status = 1;
                break;
            }
            pixels = buffer;
            capacity = size;
        }
        if (fread(pixels, 1, size, stdin) != size) {
            status = 1;
            break;
        }

        TessBaseAPISetVariable(api, "tessedit_char_whitelist", whitelists[preset]);
        TessBaseAPIClearAdaptiveClassifier(api);
        TessBaseAPISetImage(api, pixels, width, height, 1, width);
        TessBaseAPISetSourceResolution(api, 300);
        char *text = TessBaseAPIGetUTF8Text(api);
        size_t length = text == NULL ? 0 : strlen(text);
        int write_error = printf("%zu\n", length) < 0 ||
                          (length > 0 && fwrite(text, 1, length, stdout) != length) ||
                          fflush(stdout) != 0;
        if (text != NULL) {
            TessDeleteText(text);
        }
        TessBaseAPIClear(api);
        if (write_error) {
            status = 1;
            break;
        }
    }

    free(pixels);
    TessBaseAPIDelete(api);
    return status;
}
