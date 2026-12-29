package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/unicode/norm"
)

type pageReader struct {
	engine, data, kind string
	width, height      int
	workerPath         string
	worker             *ocrWorker
	lastPatch          []byte
	lastNumber         int
	patchAge           int
}

func executableName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

func newPageReader(m mediaTools, area pixelBox, kind string) (*pageReader, error) {
	dir := filepath.Dir(m.FFmpeg)
	if _, err := os.Stat(filepath.Join(dir, executableName("tesseract"))); err != nil {
		dir = filepath.Join(dir, "ocr")
	}
	engine := filepath.Join(dir, executableName("tesseract"))
	data := filepath.Join(dir, "tessdata")
	if filepath.Base(dir) == "Helpers" {
		data = filepath.Join(dir, "..", "Resources", "tessdata")
	}
	if _, err := os.Stat(engine); err != nil {
		engine, err = exec.LookPath(executableName("tesseract"))
		if err != nil {
			return nil, err
		}
		data = ""
	}
	workerPath := filepath.Join(dir, executableName("page-ocr"))
	if _, err := os.Stat(workerPath); err != nil {
		workerPath = ""
	}
	const maxHeight = 124
	scale := min(1, 560/float64(area.W), float64(maxHeight)/float64(area.H))
	return &pageReader{
		engine: engine, data: data, kind: kind, workerPath: workerPath,
		width:  max(12, int(math.Round(float64(area.W)*scale))),
		height: max(12, int(math.Round(float64(area.H)*scale))),
	}, nil
}

func (r *pageReader) read(ctx context.Context, rgb []byte) (int, error) {
	patch := make([]byte, 0, r.width*r.height)
	for i := 0; i < len(rgb); i += 3 {
		patch = append(patch, byte((77*int(rgb[i])+150*int(rgb[i+1])+29*int(rgb[i+2])+128)>>8))
	}
	r.patchAge++
	if bytes.Equal(patch, r.lastPatch) ||
		(r.lastNumber > 0 && r.patchAge < 8 && nearlySamePatch(patch, r.lastPatch)) {
		return r.lastNumber, nil
	}
	image := pageImage(patch, r.width, r.height)
	preset := ocrUnrestricted
	if r.kind == "status" {
		preset = ocrStatus
	}
	text, err := r.recognize(ctx, image, preset)
	if err != nil {
		return 0, err
	}
	number := parsePageNumber(text, r.kind)
	if number == 0 && r.kind == "status" {
		text, err = r.recognize(ctx, image, ocrDigitsAndSlash)
		if err != nil {
			return 0, err
		}
		number = parsePageNumber(text, r.kind)
	}
	r.lastPatch, r.lastNumber, r.patchAge = patch, number, 0
	return number, nil
}

func nearlySamePatch(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	different := 0
	for i, value := range a {
		if absInt(int(value)-int(b[i])) > 16 {
			different++
			if different >= 4 {
				return false
			}
		}
	}
	return true
}

type ocrPreset int

const (
	ocrUnrestricted ocrPreset = iota
	ocrStatus
	ocrDigitsAndSlash
)

var cliWhitelists = [...]string{"", "0123456789/ Slideof第页", "0123456789/"}

func (r *pageReader) close() {
	if r.worker != nil {
		r.worker.close()
		r.worker = nil
	}
}

func (r *pageReader) recognize(scanCtx context.Context, image ocrImage, preset ocrPreset) (string, error) {
	// The first process launch can include OS binary validation and model loading.
	timeout := 2 * time.Second
	if r.worker == nil {
		timeout = 12 * time.Second
	}
	ctx, cancel := context.WithTimeout(scanCtx, timeout)
	defer cancel()
	if r.worker == nil && r.workerPath != "" {
		worker, err := startOCRWorker(scanCtx, r.workerPath, r.data)
		if err == nil {
			r.worker = worker
		} else {
			r.workerPath = ""
		}
	}
	if r.worker != nil {
		text, err := r.worker.read(ctx, image, preset)
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if err == nil {
			return text, nil
		}
		r.close()
		r.workerPath = ""
	}
	args := []string{"stdin", "stdout", "--psm", "7", "-l", "eng", "--dpi", "300"}
	if whitelist := cliWhitelists[preset]; whitelist != "" {
		args = append(args, "-c", "tessedit_char_whitelist="+whitelist)
	}
	if r.data != "" {
		args = append(args, "--tessdata-dir", r.data)
	}
	header := fmt.Appendf(nil, "P5\n%d %d\n255\n", image.width, image.height)
	cmd := mediaCommand(ctx, r.engine, args...)
	cmd.Stdin = io.MultiReader(bytes.NewReader(header), bytes.NewReader(image.pixels))
	result, err := cmd.Output()
	return string(result), err
}

func parsePageNumber(text, kind string) int {
	text = strings.TrimSpace(norm.NFKC.String(text))
	numbers := strings.FieldsFunc(text, func(r rune) bool { return r < '0' || r > '9' })
	if len(numbers) == 0 {
		return 0
	}
	current, _ := strconv.Atoi(numbers[0])
	if current < 1 || current > 5000 {
		return 0
	}
	if kind == "digit" && strings.Trim(text, " |｜[]()") == numbers[0] {
		return current
	}
	if kind == "status" {
		if len(numbers) == 1 && (strings.Contains(text, "第") || strings.Contains(strings.ToLower(text), "slide")) {
			return current
		}
		if len(numbers) == 2 {
			total, _ := strconv.Atoi(numbers[1])
			if current <= total && total <= 5000 {
				return current
			}
		}
	}
	return 0
}

type ocrImage struct {
	pixels        []byte
	width, height int
}

func pageImage(patch []byte, width, height int) ocrImage {
	const border = 14
	scale := 5
	if width >= 300 {
		scale = 3
	}
	w, h := width*scale+2*border, height*scale+2*border
	var histogram [256]int
	for _, value := range patch {
		histogram[value]++
	}
	percentile := func(percent int) int {
		target := max(1, len(patch)*percent/100)
		for value, count := range histogram {
			target -= count
			if target <= 0 {
				return value
			}
		}
		return 255
	}
	low, high := percentile(1), percentile(90)
	pixels := bytes.Repeat([]byte{255}, w*h)
	for y := 0; y < height*scale; y++ {
		for x := 0; x < width*scale; x++ {
			value := int(patch[(y/scale)*width+x/scale])
			if high-low >= 24 {
				value = min(255, max(0, (value-low)*255/(high-low)))
			}
			pixels[(y+border)*w+x+border] = byte(value)
		}
	}
	return ocrImage{pixels: pixels, width: w, height: h}
}

func absInt(value int) int {
	return max(value, -value)
}
