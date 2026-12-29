package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// Missing tools are acceptable for source-only tests. A packaged build always
// sets LECTUREFRAME_BIN and must exercise the complete processing chain.
func requireTool(t *testing.T, available bool, name string) {
	t.Helper()
	if available {
		return
	}
	if os.Getenv("LECTUREFRAME_BIN") != "" {
		t.Fatalf("missing packaged dependency: %s", name)
	}
	t.Skipf("requires %s", name)
}

func testMediaTools(t *testing.T) mediaTools {
	t.Helper()
	tools := locateMedia()
	for _, path := range []string{tools.FFmpeg, tools.FFprobe} {
		_, err := exec.LookPath(path)
		requireTool(t, err == nil, path)
	}
	return tools
}

// Generate a deterministic, lossless recording without any personal data.
func courseFixture(t *testing.T, numbers bool) string {
	t.Helper()
	tools := testMediaTools(t)
	w, h := 960, 600
	if numbers {
		w, h = 384, 240
	}
	path := filepath.Join(t.TempDir(), "课堂 演示.mkv")
	cmd := exec.CommandContext(t.Context(), tools.FFmpeg, "-v", "error", "-f", "rawvideo", "-pix_fmt", "rgba", "-s", fmt.Sprintf("%dx%d", w, h), "-r", "4", "-i", "pipe:0", "-c:v", "ffv1", path)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	f, err := opentype.Parse(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: 34, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		t.Fatal(err)
	}
	defer face.Close()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	for i := range 4 {
		frame := image.NewRGBA(image.Rect(0, 0, w, h))
		rect := func(x, y, width, height int, r, g, b uint8) {
			draw.Draw(frame, image.Rect(x, y, x+width, y+height), image.NewUniform(color.RGBA{r, g, b, 255}), image.Point{}, draw.Src)
		}
		title := func(x, y int, s string) {
			d := font.Drawer{Dst: frame, Src: image.Black, Face: face, Dot: fixed.P(x, y)}
			d.DrawString(s)
		}
		rect(0, 0, w, h, 16, 16, 16)
		if numbers {
			rect(0, 0, 256, 144, 240, 240, 240)
			if i == 3 {
				rect(0, 0, 256, 144, 148, 199, 240)
			}
			title(25, 51, "Example")
			if i == 1 {
				rect(98, 75, 7, 6, 0, 0, 0)
			}
			rect(16, 160, 336, 55, 255, 255, 255)
			if i < 3 {
				title(46, 200, fmt.Sprintf("Slide %d of 20", 11+i%2))
			}
		} else {
			rect(60, 45, 840, 473, uint8(246-i*31), uint8(240-i*10), uint8(209+i*13))
			title(100, 108, fmt.Sprintf("LectureFrame  /  %02d", i+1))
			rect(100, 131, 760, 3, 31, 47, 78)
			for j := range 6 {
				rect(131+j*110, 214+(j+i)%4*36, 70, 228-(j+i)%4*36, 30, 77, 145)
			}
		}
		for range 16 {
			if _, err := in.Write(frame.Pix); err != nil {
				in.Close()
				cmd.Wait()
				t.Fatalf("write fixture: %v: %s", err, stderr.String())
			}
		}
	}
	in.Close()
	if err := cmd.Wait(); err != nil {
		t.Fatalf("encode fixture: %v: %s", err, stderr.String())
	}
	return path
}

// Optional cross-codec matrix produced by scripts/samples.sh using a separate
// development FFmpeg with H.264, HEVC, VP9 and AV1 encoders.
func TestRecordingFormats(t *testing.T) {
	dir := os.Getenv("LECTUREFRAME_SAMPLES")
	if dir == "" {
		return
	}
	m := locateMedia()
	files, issues := videoFiles(t.Context(), []string{dir})
	if len(files) < 10 || len(issues) > 0 {
		t.Fatalf("incomplete recording set: %d files, %v", len(files), issues)
	}
	for _, path := range files {
		t.Run(filepath.Base(path), func(t *testing.T) {
			v, err := m.probe(t.Context(), path)
			if err != nil {
				t.Fatal(err)
			}
			r := newRecording(v, options{})
			b, err := m.previewBitmap(t.Context(), v, fullFrame(r))
			if err != nil {
				t.Fatal(err)
			}
			w, h := b.Size()
			if w != v.Width || h != v.Height {
				t.Fatalf("preview size %dx%d, video size %dx%d", w, h, v.Width, v.Height)
			}
			if v.Name == "纵向.mp4" && w >= h || v.Name == "细则 4K.mp4" && (w != 3840 || h != 2160) {
				t.Fatalf("size %d × %d", w, h)
			}
			box := fullFrame(r).box
			pages, err := m.scan(t.Context(), v, box, scanSettings["normal"], func(float64) {})
			if err != nil || len(visibleTimes(pages)) != 1 {
				t.Fatalf("pages %v, error %v", pages, err)
			}
			if err := writePDF(t.Context(), m, filepath.Join(t.TempDir(), "笔记.pdf"), v, []pdfPage{{Seconds: visibleTimes(pages)[0], Box: box}}); err != nil {
				t.Fatal(err)
			}
		})
	}
}
