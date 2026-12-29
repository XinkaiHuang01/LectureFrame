#include <opencv2/core.hpp>
#include <opencv2/imgproc.hpp>

#include <cmath>
#include <cstdio>
#include <cstdlib>
#include <vector>

#ifdef _WIN32
#include <fcntl.h>
#include <io.h>
#endif

namespace {
cv::Mat alignmentImage(const cv::Mat &frame) {
    // Keep fixed video borders and playback chrome out of the displacement estimate.
    const int marginX = frame.cols / 10;
    const int marginY = frame.rows / 12;
    const cv::Rect interior(marginX, marginY, frame.cols - 2 * marginX, frame.rows - 2 * marginY);
    cv::Mat gray;
    cv::cvtColor(frame(interior), gray, cv::COLOR_RGB2GRAY);
    cv::GaussianBlur(gray, gray, cv::Size(3, 3), 0.65);
    cv::Mat centered;
    gray.convertTo(centered, CV_32F, 1.0 / 255, -cv::mean(gray)[0] / 255);
    return centered;
}
}

int main(int argc, char **argv) {
    if (argc != 3) {
        return 2;
    }
#ifdef _WIN32
    _setmode(_fileno(stdin), _O_BINARY);
#endif
    const int width = std::atoi(argv[1]);
    const int height = std::atoi(argv[2]);
    if (width < 32 || width > 1024 || height < 32 || height > 1024) {
        return 2;
    }
    const auto size = static_cast<size_t>(width) * height * 3;
    std::vector<unsigned char> first(size), second(size);
    if (std::fread(first.data(), 1, size, stdin) != size ||
        std::fread(second.data(), 1, size, stdin) != size) {
        return 2;
    }
    try {
        const auto a = alignmentImage(cv::Mat(height, width, CV_8UC3, first.data()));
        const auto b = alignmentImage(cv::Mat(height, width, CV_8UC3, second.data()));
        cv::Mat window;
        cv::createHanningWindow(window, a.size(), CV_32F);
        double confidence = 0;
        const auto shift = cv::phaseCorrelate(a, b, window, &confidence);
        if (!std::isfinite(shift.x) || !std::isfinite(shift.y) || !std::isfinite(confidence)) {
            return std::printf("0 0 0\n") < 0;
        }
        return std::printf("%.6f %.6f %.6f\n", shift.x, shift.y, confidence) < 0;
    } catch (const cv::Exception &) {
        return 1;
    }
}
