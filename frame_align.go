package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

type frameAligner func(reference, sample []byte) (x, y int, confidence float64)

func (m mediaTools) frameAligner(ctx context.Context) frameAligner {
	dir := filepath.Dir(m.FFmpeg)
	helper := filepath.Join(dir, executableName("page-align"))
	if _, err := os.Stat(helper); err != nil {
		helper = filepath.Join(dir, "vision", executableName("page-align"))
	}
	if info, err := os.Stat(helper); err != nil || !info.Mode().IsRegular() {
		return nil
	}
	available := true
	first := true
	return func(reference, sample []byte) (int, int, float64) {
		if !available || ctx.Err() != nil {
			return 0, 0, 0
		}
		limit := time.Second
		if first {
			limit = 10 * time.Second
			first = false
		}
		timeout, cancel := context.WithTimeout(ctx, limit)
		defer cancel()
		cmd := mediaCommand(timeout, helper, strconv.Itoa(scanWidth), strconv.Itoa(scanHeight))
		cmd.Stdin = io.MultiReader(bytes.NewReader(reference), bytes.NewReader(sample))
		result, err := cmd.Output()
		if err != nil {
			available = false
			return 0, 0, 0
		}
		var dx, dy, confidence float64
		if _, err := fmt.Fscan(bytes.NewReader(result), &dx, &dy, &confidence); err != nil {
			available = false
			return 0, 0, 0
		}
		// Constrain estimates to small translations with a distinct correlation peak.
		if !(confidence >= .22 && math.Abs(dx) < 8.5 && math.Abs(dy) < 6.5) {
			return 0, 0, 0
		}
		x, y := int(math.Round(dx)), int(math.Round(dy))
		if x == 0 && y == 0 {
			return 0, 0, 0
		}
		return x, y, confidence
	}
}

// Move the sample into the reference coordinates. Use reference pixels only
// where a translation leaves no overlap, so edges outside the view don't vote.
func alignedFrame(reference, sample []byte, dx, dy int) []byte {
	const row = scanWidth * 3
	aligned := bytes.Clone(reference)
	left, right := max(0, -dx), min(scanWidth, scanWidth-dx)
	for y := max(0, -dy); y < min(scanHeight, scanHeight-dy); y++ {
		from := (y+dy)*row + (left+dx)*3
		to := y*row + left*3
		n := (right - left) * 3
		copy(aligned[to:to+n], sample[from:from+n])
	}
	return aligned
}

// A light filter removes ringing and isolated block noise. Keep both the local
// difference check and a whole-frame error limit so smoothing cannot excuse a
// real content change solely because the estimated displacement is confident.
func matchesAfterCompression(reference, aligned []byte, level scanSetting) bool {
	a, b := smoothCompressionNoise(reference), smoothCompressionNoise(aligned)
	if changed(a, b, level) {
		return false
	}
	var total int
	for i := 0; i < len(a); i += 3 {
		total += colorDistance(a, b, i, i)
	}
	return total <= 65*scanWidth*scanHeight
}

func smoothCompressionNoise(frame []byte) []byte {
	const stride = scanWidth * 3
	result := bytes.Clone(frame)
	for y := 1; y < scanHeight-1; y++ {
		for i := y*stride + 3; i < (y+1)*stride-3; i++ {
			left, right := i-3, i+3
			above, below := i-stride, i+stride
			corners := int(frame[above-3]) + int(frame[above+3]) + int(frame[below-3]) + int(frame[below+3])
			neighbors := int(frame[left]) + int(frame[right]) + int(frame[above]) + int(frame[below])
			result[i] = byte((corners + 2*neighbors + 4*int(frame[i]) + 8) / 16)
		}
	}
	return result
}
