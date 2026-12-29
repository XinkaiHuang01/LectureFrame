package main

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestStandardScanIgnoresCursor(t *testing.T) {
	var movie bytes.Buffer
	for i := 0; i < 20*sampleRate; i++ {
		background := []byte{242, 243, 235}
		if i >= 8*sampleRate && i < 8*sampleRate+3 {
			background = []byte{205, 150, 140}
		}
		frame := bytes.Repeat(background, scanWidth*scanHeight)
		if i >= 10*sampleRate {
			for y := 35; y < 39; y++ {
				for x := 65; x < 140; x++ {
					pixel := (y*scanWidth + x) * 3
					copy(frame[pixel:], []byte{35, 67, 56})
				}
			}
		}
		// A stationary pointer appears, moves to another part of the slide,
		// then stays parked. Each pose lasts long enough to look stable.
		if i >= 2*sampleRate && i < 18*sampleRate {
			x := 65
			if i >= 4*sampleRate {
				x = 73
			}
			if i >= 6*sampleRate {
				x = 180
			}
			if i >= 14*sampleRate {
				x = 99
			}
			for y := 0; y < 10; y++ {
				for dx := 0; dx <= min(y/2, 4); dx++ {
					pixel := ((76+y)*scanWidth + x + dx) * 3
					copy(frame[pixel:], []byte{30, 30, 30})
				}
			}
		}
		movie.Write(frame)
	}

	pages := scanTestVideo(t, &movie, "normal")
	if len(pages) != 2 || pages[0] >= 10 || pages[1] < 10 {
		t.Fatalf("expected two slides across the 10-second change, got %v", pages)
	}
}

func TestSensitiveScanRecognizesTinyEdit(t *testing.T) {
	original := bytes.Repeat([]byte{240, 240, 240}, scanWidth*scanHeight)
	edited := bytes.Clone(original)
	for x := 51; x < 59; x++ {
		pixel := (53*scanWidth + x) * 3
		copy(edited[pixel:], []byte{12, 12, 12})
	}
	var movie bytes.Buffer
	for _, frame := range [][]byte{original, edited, original} {
		for i := 0; i < 2*sampleRate; i++ {
			movie.Write(frame)
		}
	}
	pages := scanTestVideo(t, &movie, "sensitive")
	if len(pages) != 2 || pages[0] >= 2 || pages[1] < 2 || pages[1] >= 4 {
		t.Fatalf("expected the original and the tiny edit, got %v", pages)
	}
}

func TestScanKeepsFirstVisitToEachSlide(t *testing.T) {
	colors := [][]byte{{235, 241, 233}, {192, 207, 224}, {224, 198, 171}}
	var movie bytes.Buffer
	// Revisit A and B with a different mouse position. The final visit to A
	// is intentionally the longest, so its timestamp must not replace A's first.
	visits := []struct{ page, seconds int }{{0, 2}, {1, 2}, {0, 3}, {2, 2}, {1, 3}, {0, 6}}
	for index, visit := range visits {
		frame := bytes.Repeat(colors[visit.page], scanWidth*scanHeight)
		for i := 0; i < 6; i++ {
			pixel := ((34+i)*scanWidth + 35 + index*18) * 3
			copy(frame[pixel:], []byte{30, 30, 30})
		}
		for i := 0; i < visit.seconds*sampleRate; i++ {
			movie.Write(frame)
		}
	}

	pages := scanTestVideo(t, &movie, "normal")
	if len(pages) != 3 || pages[0] >= 2 || pages[1] < 2 || pages[1] >= 4 || pages[2] < 7 || pages[2] >= 9 {
		t.Fatalf("expected the first visits to A, B, and C in that order, got %v", pages)
	}
}

func scanTestVideo(t *testing.T, movie *bytes.Buffer, sensitivity string) []float64 {
	t.Helper()
	return visibleTimes(detectTestVideo(t, movie, sensitivity))
}

func detectTestVideo(t *testing.T, movie *bytes.Buffer, sensitivity string) []scannedPage {
	t.Helper()
	m := testMediaTools(t)
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "scan.mkv")
	cmd := exec.CommandContext(ctx, m.FFmpeg, "-v", "error", "-f", "rawvideo",
		"-pixel_format", "rgb24", "-video_size", fmt.Sprintf("%dx%d", scanWidth, scanHeight),
		"-framerate", fmt.Sprint(sampleRate), "-i", "pipe:0", "-c:v", "ffv1", path)
	cmd.Stdin = movie
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("create test recording: %v %s", err, output)
	}
	v, err := m.probe(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	pages, err := m.scan(ctx, v, pixelBox{W: v.Width, H: v.Height}, scanSettings[sensitivity], func(float64) {})
	if err != nil {
		t.Fatal(err)
	}
	return pages
}

func TestScanKeepsCompleteAnimationAndHidesEarlierFrames(t *testing.T) {
	first := bytes.Repeat([]byte{244, 244, 244}, scanWidth*scanHeight)
	drawTestText(first, 27, 27)
	second := bytes.Clone(first)
	drawTestText(second, 27, 57)
	complete := bytes.Clone(second)
	drawTestText(complete, 27, 87)
	other := bytes.Clone(first)
	drawTestText(other, 51, 37)
	pages := detectTestVideo(t, stableTestMovie(first, second, complete, other), "normal")
	if len(pages) != 4 || !pages[0].Hidden || !pages[1].Hidden || pages[2].Hidden || pages[3].Hidden {
		t.Fatalf("expected two recoverable animation steps and two visible pages, got %+v", pages)
	}
	if pages[2].First != 0 || pages[2].Seconds < 6 {
		t.Fatalf("the complete frame should retain the earlier position, got %+v", pages[2])
	}
}

func TestScanReplacesBlurredFirstVisitWithSharperRepeat(t *testing.T) {
	sharp := bytes.Repeat([]byte{244, 244, 244}, scanWidth*scanHeight)
	drawTestText(sharp, 27, 27)
	drawTestText(sharp, 75, 59)
	soft := bytes.Clone(sharp)
	for y := 1; y < scanHeight-1; y++ {
		for x := 1; x < scanWidth-1; x++ {
			var sum int
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					sum += int(sharp[((y+dy)*scanWidth+x+dx)*3])
				}
			}
			i := (y*scanWidth + x) * 3
			soft[i], soft[i+1], soft[i+2] = byte(sum/9), byte(sum/9), byte(sum/9)
		}
	}
	other := bytes.Repeat([]byte{177, 220, 245}, scanWidth*scanHeight)
	drawTestText(other, 38, 60)
	jitter := bytes.Clone(soft)
	for y := 0; y < scanHeight; y++ {
		start := y * scanWidth * 3
		copy(jitter[start+3:start+scanWidth*3], soft[start:start+(scanWidth-1)*3])
	}
	for _, sample := range []struct {
		name  string
		image []byte
	}{{"blur", soft}, {"blur with small displacement", jitter}} {
		t.Run(sample.name, func(t *testing.T) {
			pages := detectTestVideo(t, stableTestMovie(sample.image, other, sharp, sample.image), "normal")
			if len(pages) != 3 || !pages[0].Hidden || pages[1].Hidden || pages[2].Hidden ||
				pages[1].First != 0 || pages[1].Seconds < 6 || pages[2].First < 3 || pages[2].Seconds >= 6 {
				t.Fatalf("expected the sharp repeat in the first slot and blur recoverable, got %+v", pages)
			}
		})
	}

}

func TestDistinctPageNumbersPreventGroupingIncrementalImages(t *testing.T) {
	first := bytes.Repeat([]byte{244, 244, 244}, scanWidth*scanHeight)
	drawTestText(first, 27, 27)
	second := bytes.Clone(first)
	drawTestText(second, 27, 57)
	collection := pageCollection{last: -1, level: scanSettings["normal"], duration: 8}
	collection.add(stableRun{frame: first, number: 1})
	collection.add(stableRun{frame: second, number: 2, first: 12, last: 23})
	pages := collection.pages()
	if len(pages) != 2 || pages[0].Hidden || pages[1].Hidden {
		t.Fatalf("expected both numbered slides to stay visible: %+v", pages)
	}
}

func drawTestText(frame []byte, left, top int) {
	for glyph := 0; glyph < 11; glyph++ {
		for y := 0; y < 11; y++ {
			for x := 0; x < 7; x++ {
				if x >= 2 && x < 5 && y >= 2 && y < 5 || x >= 2 && x < 5 && y >= 7 && y < 9 {
					continue
				}
				i := ((top+y)*scanWidth + left + glyph*9 + x) * 3
				frame[i], frame[i+1], frame[i+2] = 24, 24, 24
			}
		}
	}
}

func stableTestMovie(frames ...[]byte) *bytes.Buffer {
	var movie bytes.Buffer
	for _, frame := range frames {
		for i := 0; i < 3*sampleRate; i++ {
			movie.Write(frame)
		}
	}
	return &movie
}

func visibleTimes(pages []scannedPage) []float64 {
	var times []float64
	for _, page := range pages {
		if !page.Hidden {
			times = append(times, page.Seconds)
		}
	}
	return times
}
