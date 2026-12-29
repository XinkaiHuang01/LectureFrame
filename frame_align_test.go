package main

import (
	"bytes"
	"context"
	"testing"
)

func TestOpenCVAlignsJitterWithoutMergingNewContent(t *testing.T) {
	tools := locateMedia()
	align := tools.frameAligner(context.Background())
	requireTool(t, align != nil, "the bundled OpenCV helper")

	sharp := bytes.Repeat([]byte{245, 244, 239}, scanWidth*scanHeight)
	drawTestText(sharp, 34, 27)
	drawTestText(sharp, 73, 49)
	drawTestText(sharp, 54, 83)
	drawTestText(sharp, 133, 106)
	const dx, dy = 6, -4
	transformed := shiftTestFrame(sharp, dx, dy)
	gotX, gotY, confidence := align(sharp, transformed)
	if confidence < .7 || gotX != dx || gotY != dy {
		t.Fatalf("estimated (%d, %d), confidence=%f, want (%d, %d)", gotX, gotY, confidence, dx, dy)
	}
	if got := alignedFrame(sharp, transformed, gotX, gotY); !bytes.Equal(got, sharp) {
		t.Fatal("aligned frame does not match reference")
	}

	newSlide := bytes.Clone(sharp)
	for y := 49; y < 60; y++ {
		for x := 73; x < 171; x++ {
			i := (y*scanWidth + x) * 3
			copy(newSlide[i:i+3], []byte{245, 244, 239})
		}
	}
	drawTestText(newSlide, 83, 69)
	newSlide = shiftTestFrame(newSlide, dx, dy)
	run := func(frame []byte, first int) stableRun {
		score := focusScore(frame)
		return stableRun{frame: frame, first: first, last: first + 8, quality: score, initialQuality: score}
	}
	raw := pageCollection{last: -1, level: scanSettings["normal"], duration: 9}
	corrected := raw
	corrected.align = align
	for _, collection := range []*pageCollection{&raw, &corrected} {
		collection.add(run(sharp, 0))
		collection.add(run(transformed, 12))
		collection.add(run(newSlide, 24))
	}
	if got := len(visibleTimes(raw.pages())); got != 3 {
		t.Fatalf("without alignment expected the shifted frame to be split, got %d", got)
	}
	got := corrected.pages()
	if len(got) != 3 || got[0].Hidden || !got[1].Hidden || got[2].Hidden || got[2].First != 6 {
		t.Fatalf("alignment should hide only the translated duplicate: %+v", got)
	}

	distinct := pageCollection{last: -1, level: scanSettings["normal"], duration: 6, align: align}
	first, second := run(sharp, 0), run(transformed, 12)
	first.number, second.number = 12, 13
	distinct.add(first)
	distinct.add(second)
	if got := len(visibleTimes(distinct.pages())); got != 2 {
		t.Fatalf("expected distinct page numbers to override alignment, got %d pages", got)
	}
}

func shiftTestFrame(original []byte, dx, dy int) []byte {
	const row = scanWidth * 3
	result := bytes.Repeat(original[:3], scanWidth*scanHeight)
	left, right := max(0, -dx), min(scanWidth, scanWidth-dx)
	for y := max(0, -dy); y < min(scanHeight, scanHeight-dy); y++ {
		from := y*row + left*3
		to := (y+dy)*row + (left+dx)*3
		copy(result[to:to+(right-left)*3], original[from:from+(right-left)*3])
	}
	return result
}
