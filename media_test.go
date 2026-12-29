package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestVideoToPDF(t *testing.T) {
	input := os.Getenv("SLIDEFRAME_TEST_VIDEO")
	if input == "" {
		input = courseFixture(t, false)
	}
	m := locateMedia()
	ctx := context.Background()
	v, err := m.probe(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	box, err := (cropBox{60.0 / 960, 45.0 / 600, 840.0 / 960, 473.0 / 600}).pixels(v)
	if err != nil {
		t.Fatal(err)
	}
	guess, err := m.autoCrop(ctx, v)
	if err != nil {
		t.Fatal(err)
	}
	detected, err := guess.pixels(v)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("automatic crop: %+v", detected)
	if abs(detected.X-box.X) > 4 || abs(detected.Y-box.Y) > 4 || abs(detected.W-box.W) > 6 || abs(detected.H-box.H) > 6 {
		t.Fatalf("auto-crop did not find the slide bounds: %+v / %+v", detected, box)
	}
	results, err := m.scan(ctx, v, box, scanSettings["sensitive"], func(float64) {})
	if err != nil {
		t.Fatal(err)
	}
	pages := visibleTimes(results)
	t.Logf("selected frames: %v", pages)
	if len(pages) != 4 {
		t.Fatalf("expected four pages, got %v", pages)
	}
	for i, p := range pages {
		if p < float64(i*4)+0.5 || p >= float64((i+1)*4)-0.25 {
			t.Fatalf("page %d at %f", i, p)
		}
	}
	final := os.Getenv("SLIDEFRAME_TEST_PDF")
	if final == "" {
		final = filepath.Join(t.TempDir(), "sample.pdf")
	}
	frames := make([]pdfPage, len(pages))
	for i, seconds := range pages {
		frames[i] = pdfPage{Seconds: seconds, Box: box}
	}
	frames[1].Box = pixelBox{X: 100, Y: 75, W: 640, H: 400}
	if err := writePDF(ctx, m, final, v, frames); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(final)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(before, []byte("%PDF-1.4")) || bytes.Count(before, []byte("/Subtype /Image /Width 840 /Height 473")) != 3 || bytes.Count(before, []byte("/Subtype /Image /Width 640 /Height 400")) != 1 {
		t.Fatal("expected the custom crop on page 2 and default crops on the other three pages")
	}
	if bytes.Count(before, []byte("/Dest [")) != 4 || !bytes.HasSuffix(before, []byte("%%EOF\n")) {
		t.Fatal("expected four bookmarks and a closed PDF")
	}
	if err := writePDF(ctx, m, final, v, []pdfPage{frames[0], {Seconds: v.Duration + 1, Box: box}}); err == nil {
		t.Fatal("invalid page exported")
	}
	if leftovers, err := filepath.Glob(filepath.Join(filepath.Dir(final), ".slideframe-*.pdf")); err != nil || len(leftovers) != 0 {
		t.Fatalf("temporary PDF files left after export: %v, %v", leftovers, err)
	}
	after, err := os.ReadFile(final)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("failed export replaced existing PDF")
	}
}

func TestTrashGuard(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.mp4")
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	source, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	called := false
	move := func(got string) error {
		called = true
		if got != path {
			t.Fatalf("unexpected path %s", got)
		}
		return errors.New("trash unavailable")
	}
	if err := trashAfterExport(path, source, move); err == nil || !called {
		t.Fatal("failed to surface move failure")
	}
	if err := os.WriteFile(path, []byte("different content"), 0600); err != nil {
		t.Fatal(err)
	}
	called = false
	if err := trashAfterExport(path, source, move); err == nil || called {
		t.Fatal("changed input must stay in place")
	}
}

func abs(n int) int { return max(n, -n) }
