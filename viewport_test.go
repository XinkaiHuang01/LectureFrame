package main

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func near(a, b float32) bool { return math.Abs(float64(a-b)) < .0005 }

func TestViewportGestures(t *testing.T) {
	v := viewport{width: 912, height: 566, sourceW: 3840, sourceH: 2160, density: 2}
	r := &recording{}
	v.reset()
	x, y := float32(627), float32(184)
	u, w := framePoint(v.geometry(), x, y)
	for _, ev := range []ui.InputEvent{
		{Kind: ui.InputScroll, X: x, Y: y, DY: -90},
		{Kind: ui.InputZoom, X: x, Y: y, Scale: 1.5},
		{Kind: ui.InputScroll, X: x, Y: y, Mods: ui.Ctrl, Precise: true, DY: -68},
	} {
		previous := v.zoom
		if !v.input(r, ev) || v.zoom <= previous {
			t.Errorf("zoom did not increase for %+v", ev)
		}
		u2, w2 := framePoint(v.geometry(), x, y)
		if !near(u, u2) || !near(w, w2) {
			t.Fatalf("zoom drift (%f, %f) -> (%f, %f)", u, w, u2, w2)
		}
	}
	v.panBy(99999, 99999)
	if b := v.geometry(); !near(b.X, 0) || !near(b.Y, 0) {
		t.Fatalf("panned beyond top-left edge: %v", b)
	}
	v.panBy(-99999, -99999)
	if b := v.geometry(); !near(b.X+b.W, v.width) || !near(b.Y+b.H, v.height) {
		t.Fatalf("bottom-right edge: %+v", b)
	}
	v.zoomBy(1000)
	if v.zoom != 16 {
		t.Fatal("zoom must be bounded")
	}
	v.zoomBy(.001)
	if v.zoom != 1 || v.cx != .5 || v.cy != .5 {
		t.Fatal("did not return to fit")
	}
	for _, width := range []float32{3840, 1280, 480} {
		v.sourceW, v.sourceH = width, width*9/16
		v.actualSize()
		b := v.geometry()
		if !near(b.W*2, v.sourceW) || !near(b.H*2, v.sourceH) {
			t.Fatalf("1:1 at 2x display density: %v", b)
		}
	}
}

func TestMagnifierUsesOriginalPixels(t *testing.T) {
	view := ui.Rect{X: 16, Y: 64, W: 980, H: 684}
	frame := ui.Rect{X: 16, Y: 125, W: 980, H: 552}
	src := ui.Rect{X: 184, Y: 94, W: 3120, H: 1752}
	contains := func(a, b ui.Rect) bool {
		return b.X >= a.X-.01 && b.Y >= a.Y-.01 && b.X+b.W <= a.X+a.W+.01 && b.Y+b.H <= a.Y+a.H+.01
	}
	for _, x := range []float32{16, 320, 640, 996} {
		for _, y := range []float32{125, 301, 521, 677} {
			dst, region, mark, ok := magnifierRegions(view, frame, src, x, y)
			if !ok || !contains(view, dst) || !contains(src, region) || !contains(frame, mark) || !contains(mark, ui.Rect{X: x, Y: y}) {
				t.Fatalf("loupe near %v,%v: %v %v %v", x, y, dst, region, mark)
			}
			if !near(dst.W/mark.W, 3) || !near(region.W/mark.W, src.W/frame.W) {
				t.Fatal("magnification or original pixel mapping changed")
			}
		}
	}
	if _, _, _, ok := magnifierRegions(view, frame, src, 160, 70); ok {
		t.Fatal("magnifier outside the video")
	}
}

func TestZoomedCrop(t *testing.T) {
	r := &recording{Mode: cropAll, Draft: whole}
	v := viewport{width: 800, height: 450, sourceW: 1920, sourceH: 1080, density: 1}
	v.reset()
	v.zoomBy(2)
	drag := func(x, y, x2, y2 float32, cancel bool) {
		v.input(r, ui.InputEvent{Kind: ui.InputPointerDown, X: x, Y: y})
		v.input(r, ui.InputEvent{Kind: ui.InputPointerMove, X: x2, Y: y2})
		v.input(r, ui.InputEvent{Kind: ui.InputPointerUp, X: x2, Y: y2, Canceled: cancel})
	}
	drag(600, 315, 200, 135, false)
	if !near(float32(r.Draft.W), .25) || !near(float32(r.Draft.X), .375) || !near(float32(r.Draft.Y), .4) || !near(float32(r.Draft.H), .2) {
		t.Fatalf("zoomed crop: %+v", r.Draft)
	}
	before := r.Draft
	drag(200, 135, 80, 75, true)
	if r.Draft != before {
		t.Fatal("cancelled resize changed draft")
	}
	drag(200, 135, 80, 75, false)
	if !near(float32(r.Draft.X), .30) || r.Draft.H <= before.H {
		t.Fatalf("resize: %+v", r.Draft)
	}
	before = r.Draft
	v.hand = true
	drag(300, 215, 401, 333, false)
	if before != r.Draft || near(v.cx, .5) || near(v.cy, .5) {
		t.Fatal("hand tool should pan without editing")
	}
}
