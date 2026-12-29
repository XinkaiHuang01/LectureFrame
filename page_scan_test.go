package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestParsePageNumber(t *testing.T) {
	tests := []struct {
		text, kind string
		want       int
	}{
		{" １３７\n", "digit", 137},
		{"137 / 140", "digit", 0},
		{"45 |", "digit", 45},
		{"slide 45", "digit", 0},
		{"Slide 137 of 140", "status", 137},
		{"第 137 页", "status", 137},
		{"138 / 137", "status", 0},
		{"0/140", "status", 0},
	}
	for _, tt := range tests {
		if got := parsePageNumber(tt.text, tt.kind); got != tt.want {
			t.Errorf("parsePageNumber(%q, %q) = %d, want %d", tt.text, tt.kind, got, tt.want)
		}
	}
}

func TestScanWithPageNumbersRetainsUnreadableSlide(t *testing.T) {
	path := os.Getenv("LECTUREFRAME_HYBRID_FIXTURE")
	if path == "" {
		path = courseFixture(t, true)
	}
	ctx := context.Background()
	m := locateMedia()
	v, err := m.probe(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	area := pixelBox{X: 16, Y: 160, W: 336, H: 55}
	reader, err := newPageReader(m, area, "status")
	requireTool(t, err == nil, "Tesseract")
	box := pixelBox{Y: 0, W: 256, H: 144}
	visualPages, err := m.scan(ctx, v, box, scanSettings["normal"], func(float64) {})
	if err != nil {
		t.Fatal(err)
	}
	visual := visibleTimes(visualPages)
	if len(visual) != 2 {
		t.Fatalf("expected the small change to need a page number, got %v", visual)
	}
	detected, err := m.detectPages(ctx, v, box, scanSettings["normal"], func(float64) {}, area, reader, func(err error) {
		t.Errorf("page number recognition failed: %v", err)
	})
	if err != nil {
		t.Fatal(err)
	}
	pages := visibleTimes(detected)
	firstVisits := []float64{0, 4, 12}
	if len(pages) != len(firstVisits) {
		t.Fatalf("expected three pages, including the one without a number, got %v", pages)
	}
	for i, start := range firstVisits {
		if pages[i] < start || pages[i] >= start+4 {
			t.Fatalf("page %d should come from its first visit, got %v", i+1, pages)
		}
	}
	output := filepath.Join(t.TempDir(), "课件.pdf")
	var frames []pdfPage
	for _, seconds := range pages {
		frames = append(frames, pdfPage{Seconds: seconds, Box: box})
	}
	if err := writePDF(ctx, m, output, v, frames); err != nil {
		t.Fatal(err)
	}
	pdf, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(pdf, []byte("/Count 3")) {
		t.Fatal("expected a three-page PDF")
	}
	// The command-line fallback takes a PGM over stdin. Exercise it separately
	// so an unavailable worker cannot silently degrade to visual-only results.
	cliReader, err := newPageReader(m, area, "status")
	if err != nil {
		t.Fatal(err)
	}
	cliReader.workerPath = filepath.Join(t.TempDir(), "missing-worker")
	viaCLI, err := m.detectPages(ctx, v, box, scanSettings["normal"], func(float64) {}, area, cliReader, func(err error) {
		t.Errorf("page number fallback failed: %v", err)
	})
	if err != nil || !slices.Equal(visibleTimes(viaCLI), pages) {
		t.Fatalf("command-line OCR should match the worker: %+v, %v", viaCLI, err)
	}
	failedReader, err := newPageReader(m, area, "status")
	if err != nil {
		t.Fatal(err)
	}
	failedReader.workerPath = ""
	failedReader.engine = filepath.Join(t.TempDir(), "missing-ocr")
	usedFallback := false
	recovered, err := m.detectPages(ctx, v, box, scanSettings["normal"], func(float64) {}, area, failedReader, func(error) {
		usedFallback = true
	})
	if err != nil || !usedFallback || !slices.Equal(visibleTimes(recovered), visual) {
		t.Fatalf("OCR failure should keep scanning by picture: %+v, %v", recovered, err)
	}
	t.Logf("visual-only: %v, assisted: %v", visual, pages)
}

func TestPageReaderReusesOCRWorker(t *testing.T) {
	m := locateMedia()
	reader, err := newPageReader(m, pixelBox{W: 32, H: 18}, "digit")
	requireTool(t, err == nil, "Tesseract")
	requireTool(t, reader.workerPath != "", "the bundled OCR worker")
	defer reader.close()
	image := pageImage(bytes.Repeat([]byte{255}, 32*18), 32, 18)
	ctx := context.Background()
	first, err := reader.recognize(ctx, image, ocrUnrestricted)
	if err != nil || reader.worker == nil {
		t.Fatalf("read with bundled OCR worker: %q, %v", first, err)
	}
	worker := reader.worker
	second, err := reader.recognize(ctx, image, ocrStatus)
	if err != nil || reader.worker != worker {
		t.Fatalf("expected OCR worker reuse: %q, %v", second, err)
	}
}
