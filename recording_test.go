package main

import (
	"reflect"
	"slices"
	"testing"
)

func TestPageEditingPreservesOrderAndCrop(t *testing.T) {
	r := newRecording(video{Width: 1920, Height: 1080, Duration: 120}, options{})
	r.resetScan([]scannedPage{{12, 10, false}, {16, 15, true}, {25, 24, false}, {34, 31, false}})
	single := cropBox{X: .25, Y: .25, W: .5, H: .5}
	r.begin(cropOne)
	r.Draft = single
	if err := r.applyCrop(false); err != nil {
		t.Fatal(err)
	}
	r.reorder(0, 2)
	if r.Selected != 3 || r.Pages[1].Seconds != 16 || !r.Pages[1].Hidden {
		t.Fatalf("dragging changed the hidden slot: %+v", r.edit)
	}

	r.At = 53
	if err := r.saveFrame(true); err != nil {
		t.Fatal(err)
	}
	if p := r.Pages[3]; p.Seconds != 53 || p.First != 10 || p.Crop != single {
		t.Fatalf("replacement lost its original position or crop: %+v", p)
	}
	r.At = 16
	if err := r.saveFrame(true); err == nil {
		t.Fatal("allowed replacement with a duplicate hidden timestamp")
	}
	r.At = 7
	if err := r.saveFrame(false); err != nil {
		t.Fatal(err)
	}
	if r.Selected != 4 || r.Pages[4].Seconds != 7 {
		t.Fatal("a manually sorted recording should insert after the selected page")
	}
	r.begin(cropAll)
	r.Draft = cropBox{W: .75, H: .75}
	if err := r.applyCrop(false); err != nil {
		t.Fatal(err)
	}
	out, err := r.exportPages()
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 4 || out[2].Box != (pixelBox{480, 270, 960, 540}) || out[3].Box != (pixelBox{0, 0, 1440, 810}) {
		t.Fatalf("individual and inherited crops: %+v", out)
	}
	if got := []float64{out[0].Seconds, out[1].Seconds, out[2].Seconds, out[3].Seconds}; !slices.Equal(got, []float64{25, 34, 53, 7}) {
		t.Fatalf("unexpected export order: %v", got)
	}
	before := r.snapshot()
	r.resetScan([]scannedPage{{16, 14, true}, {53, 50, false}})
	after := r.snapshot()
	if r.Sorted || r.Selected != 1 || r.At != 53 || r.previewCrop() != single {
		t.Fatalf("rescan lost crop or selected a hidden page: %+v", after)
	}
	if !r.undoEdit(false) || !reflect.DeepEqual(r.edit, before) || !r.undoEdit(true) || !reflect.DeepEqual(r.edit, after) {
		t.Fatalf("rescan undo / redo: %+v", r.edit)
	}
	r.begin(cropOne)
	if err := r.applyCrop(true); err != nil || r.previewCrop() != r.Crop {
		t.Fatalf("cannot restore default crop: %+v, %v", r.edit, err)
	}
}

func TestReadingAndFormattingTime(t *testing.T) {
	for input, want := range map[string]float64{
		"01：02：03.125": 3723.125, "2:00.75": 120.75, "  12.5  ": 12.5, "0": 0, "125:09:05": 450545,
	} {
		got, ok := readTime(input)
		if !ok || got != want {
			t.Errorf("readTime(%q) = %v, %v", input, got, ok)
		}
		if again, ok := readTime(videoTime(want)); !ok || again != want {
			t.Errorf("timestamp did not round-trip: %v -> %v", want, again)
		}
	}
	for _, input := range []string{"", "  ", "1:2:3:4", "1:2:", "1::3", "-1", "NaN", "+Inf", "1.2.3", "0x80"} {
		if _, ok := readTime(input); ok {
			t.Errorf("accepted invalid time %q", input)
		}
	}
}
