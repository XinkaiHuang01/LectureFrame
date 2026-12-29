package main

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// zoom is relative to fit. Center is a point in the currently displayed
// source region, independent of pane size, video resolution and pixel density.
type viewport struct {
	zoom, cx, cy                             float32
	width, height, sourceW, sourceH, density float32
	hand, magnifier, pixels                  bool
	drag                                     gesture
}

type gesture struct {
	kind       string
	x, y, u, v float32
	original   cropBox
}

func (v *viewport) reset() {
	v.zoom, v.cx, v.cy = 1, .5, .5
	v.hand, v.magnifier, v.pixels = false, false, false
	v.drag = gesture{}
}

func fitRect(w, h, sw, sh float32) ui.Rect {
	if w <= 0 || h <= 0 || sw <= 0 || sh <= 0 {
		return ui.Rect{}
	}
	f := min(w/sw, h/sh)
	return ui.Rect{X: (w - sw*f) / 2, Y: (h - sh*f) / 2, W: sw * f, H: sh * f}
}

func (v *viewport) geometry() ui.Rect {
	b := fitRect(v.width, v.height, v.sourceW, v.sourceH)
	scale := max(1, v.density)
	if v.pixels {
		b.W, b.H = v.sourceW/scale, v.sourceH/scale
	} else if v.zoom > 0 {
		b.W *= v.zoom
		b.H *= v.zoom
	}
	place := func(space, size, c float32) float32 {
		if size <= space {
			return (space - size) / 2
		}
		return min(0, max(space-size, space/2-size*c))
	}
	b.X = place(v.width, b.W, v.cx)
	b.Y = place(v.height, b.H, v.cy)
	if v.pixels {
		// Align to device pixels so text isn't blurred by half-pixel offsets.
		b.X = float32(math.Round(float64(b.X*scale))) / scale
		b.Y = float32(math.Round(float64(b.Y*scale))) / scale
	}
	return b
}

func (v *viewport) panBy(dx, dy float32) {
	b := v.geometry()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	v.cx = (v.width/2 - b.X - dx) / b.W
	v.cy = (v.height/2 - b.Y - dy) / b.H
	v.clampCenter()
}

func (v *viewport) clampCenter() {
	b := v.geometry()
	if b.W > 0 && b.H > 0 {
		v.cx = (v.width/2 - b.X) / b.W
		v.cy = (v.height/2 - b.Y) / b.H
	}
}

func (v *viewport) zoomAt(z, x, y float32) {
	before := v.geometry()
	v.pixels = false
	v.zoom = max(1, min(z, 16))
	if v.zoom <= 1 {
		v.reset()
		return
	}
	after := v.geometry()
	if before.W == 0 || before.H == 0 {
		return
	}
	v.cx = unit((x-before.X)/before.W) + (v.width/2-x)/after.W
	v.cy = unit((y-before.Y)/before.H) + (v.height/2-y)/after.H
	v.clampCenter()
}

func (v *viewport) zoomBy(f float32) { v.zoomAt(max(v.zoom, 1)*f, v.width/2, v.height/2) }

func (v *viewport) actualSize() {
	v.pixels = true
	v.updatePixelScale()
	v.clampCenter()
}

// Changes to the panel, display density or individual page crop should not
// silently exit 1:1. Update the zoom controls to reflect the new fit ratio.
func (v *viewport) updatePixelScale() {
	if !v.pixels {
		return
	}
	fit := fitRect(v.width, v.height, v.sourceW, v.sourceH)
	if fit.W > 0 {
		v.zoom = v.sourceW / (max(1, v.density) * fit.W)
	}
}

func unit(x float32) float32 { return min(1, max(0, x)) }

func cropRect(b ui.Rect, box cropBox) ui.Rect {
	return ui.Rect{X: b.X + b.W*float32(box.X), Y: b.Y + b.H*float32(box.Y), W: b.W * float32(box.W), H: b.H * float32(box.H)}
}

func framePoint(b ui.Rect, x, y float32) (float32, float32) {
	return unit((x - b.X) / b.W), unit((y - b.Y) / b.H)
}

func (v *viewport) input(r *recording, ev ui.InputEvent) bool {
	b := v.geometry()
	if b.W <= 0 || b.H <= 0 {
		return false
	}
	x, y := ev.X, ev.Y
	u, w := framePoint(b, x, y)
	crop := r.Mode != review
	switch ev.Kind {
	case ui.InputZoom:
		if ev.Scale > 0 {
			v.zoomAt(max(v.zoom, 1)*ev.Scale, x, y)
		}
		return true
	case ui.InputScroll:
		if ev.Precise && ev.Mods&(ui.Ctrl|ui.Cmd) == 0 {
			if v.zoom <= 1 {
				return false
			}
			v.panBy(-ev.DX, -ev.DY)
		} else {
			v.zoomAt(max(v.zoom, 1)*float32(math.Exp(-float64(ev.DY)*.006)), x, y)
		}
		return true
	case ui.InputPointerDown:
		if ev.Button != 0 && ev.Button != 2 {
			return false
		}
		if ev.Clicks == 2 && ev.Button == 0 {
			if v.zoom > 1 {
				v.reset()
			} else {
				v.zoomAt(2.5, x, y)
			}
			return true
		}
		if x < b.X || x > b.X+b.W || y < b.Y || y > b.Y+b.H {
			return false
		}
		v.drag = gesture{kind: "pan", x: x, y: y, u: u, v: w, original: r.Draft}
		if !crop || v.hand || ev.Button == 2 {
			return true
		}
		a := cropRect(b, r.Draft)
		// Grabbing a corner resizes from its opposite corner. Dragging
		// elsewhere draws a new region, including within an existing crop.
		v.drag.kind = "draw"
		near := func(a, b float32) bool { return a-b <= 12 && a-b >= -12 }
		if (near(x, a.X) || near(x, a.X+a.W)) && (near(y, a.Y) || near(y, a.Y+a.H)) {
			ax, ay := a.X, a.Y
			if x < a.X+a.W/2 {
				ax += a.W
			}
			if y < a.Y+a.H/2 {
				ay += a.H
			}
			v.drag.u, v.drag.v = framePoint(b, ax, ay)
			v.drag.kind = "resize"
		} else if r.Draft != whole && x >= a.X && x <= a.X+a.W && y >= a.Y && y <= a.Y+a.H && (near(x, a.X) || near(x, a.X+a.W) || near(y, a.Y) || near(y, a.Y+a.H)) {
			v.drag.kind = "move"
		}
		return true
	case ui.InputPointerMove, ui.InputPointerUp:
		d := &v.drag
		if d.kind == "" {
			return false
		}
		if ev.Canceled {
			if d.kind != "pan" {
				r.Draft = d.original
			}
			*d = gesture{}
			return true
		}
		switch d.kind {
		case "pan":
			v.panBy(x-d.x, y-d.y)
			d.x, d.y = x, y
		case "move":
			box := d.original
			box.X = max(0, min(1-box.W, box.X+float64(u-d.u)))
			box.Y = max(0, min(1-box.H, box.Y+float64(w-d.v)))
			r.Draft = box
		default:
			if math.Hypot(float64(x-d.x), float64(y-d.y)) > 2 {
				r.Draft = cropBox{float64(min(u, d.u)), float64(min(w, d.v)), math.Abs(float64(u - d.u)), math.Abs(float64(w - d.v))}
			}
		}
		if ev.Kind == ui.InputPointerUp {
			if r.Draft.W == 0 || r.Draft.H == 0 {
				r.Draft = d.original
			}
			*d = gesture{}
		}
		return true
	}
	return false
}

func drawSelection(p *ui.Painter, b ui.Rect, box cropBox) {
	a := cropRect(b, box)
	right, bottom := a.X+a.W, a.Y+a.H
	shade := ui.RGBA(3, 14, 33, .55)
	for _, part := range []ui.Rect{
		{X: b.X, Y: b.Y, W: b.W, H: a.Y - b.Y},
		{X: b.X, Y: bottom, W: b.W, H: b.Y + b.H - bottom},
		{X: b.X, Y: a.Y, W: a.X - b.X, H: a.H},
		{X: right, Y: a.Y, W: b.X + b.W - right, H: a.H},
	} {
		if part.W > 0 && part.H > 0 {
			p.Fill(part, shade, 0)
		}
	}
	edge := ui.Hex("#ff823d")
	p.Stroke(a, ui.RGBA(15, 28, 52, .56), 0, 3)
	p.Stroke(a, edge, 0, 1.5)
	for _, x := range []float32{a.X, right} {
		for _, y := range []float32{a.Y, bottom} {
			dx, dy := min(18, a.W/2), min(18, a.H/2)
			if x == right {
				dx = -dx
			}
			if y == bottom {
				dy = -dy
			}
			p.Line(x, y, x+dx, y, 5, edge)
			p.Line(x, y, x, y+dy, 5, edge)
			p.Fill(ui.Rect{X: x - 3.5, Y: y - 3.5, W: 7, H: 7}, ui.Hex("#fff5df"), 1.5)
		}
	}
}

func (s *studio) previewCanvas(c *ui.Context) {
	r, lens := s.active, &s.lens
	s.fetchPreview()
	buffer := s.preview.image
	ready := s.ready()
	bg := ui.Hex("#e3e8ed")
	if c.Theme().Dark || s.focus {
		bg = ui.Hex("#070e19")
	}
	canvas := ui.Box(c.Key("preview")).Focusable().Grow(1).Shrink(1).Clip().Center().Background(bg).
		Label("录像预览").Description("双击或滚轮放大，拖动平移。框选时拖动四角微调范围。")
	if !s.focus {
		canvas.Radius(radiusControl)
	}
	if s.focusCanvas {
		canvas.Focus()
		s.focusCanvas = false
	}
	if r.Trashed {
		canvas.Children(func() {
			ui.Column(c).Center().Gap(12).Children(func() {
				heading(c, "原录像已移至"+trashName())
				action(c, "显示 PDF", iFolder, outlined).OnClick(func() { s.reveal(r) })
			})
		})
		return
	}
	if s.preview.failure != "" {
		canvas.Children(func() {
			ui.Column(c).Center().Padding(16).Gap(8).Children(func() {
				quiet(c, s.preview.failure).MaxLines(3)
				action(c, "重新读取", iRetry, outlined).OnClick(s.preview.clear)
			})
		})
		return
	}
	if ready && s.busy == "" {
		cursor := ui.CursorZoomIn
		if lens.zoom > 1 {
			cursor = ui.CursorGrab
		}
		if r.Mode != review && !lens.hand {
			cursor = ui.CursorCrosshair
		}
		if lens.drag.kind == "pan" {
			cursor = ui.CursorGrabbing
		}
		canvas.Cursor(cursor).HandleInput(func(ev ui.InputEvent) bool {
			if s.active != r || s.busy != "" || s.modal != nil || !s.ready() {
				return false
			}
			return lens.input(r, ev)
		})
	}
	if buffer != nil {
		box := r.previewCrop()
		src, _ := box.pixels(r.video)
		bw, bh := buffer.Size()
		var mouseX, mouseY float32
		var magnify bool
		if ready && s.busy == "" && s.modal == nil && lens.drag.kind == "" && (lens.magnifier || c.KeyDown(ui.KeyM) && !c.FocusTakesText()) {
			mouseX, mouseY, magnify = canvas.PointerPosition()
		}
		canvas.Draw(func(p *ui.Painter, rect ui.Rect) {
			lens.width, lens.height, lens.sourceW, lens.sourceH, lens.density = rect.W, rect.H, float32(src.W), float32(src.H), p.Scale()
			lens.updatePixelScale()
			b := lens.geometry()
			b.X += rect.X
			b.Y += rect.Y
			sx, sy := float32(bw)/float32(r.Width), float32(bh)/float32(r.Height)
			source := ui.Rect{X: float32(src.X) * sx, Y: float32(src.Y) * sy, W: float32(src.W) * sx, H: float32(src.H) * sy}
			p.Clip(rect, 0, func() {
				p.ImageRegion(buffer, source, b, ui.ImageOptions{})
				if r.Mode != review && ready {
					drawSelection(p, b, r.Draft)
				}
				if magnify {
					drawMagnifier(p, buffer, rect, b, source, rect.X+mouseX, rect.Y+mouseY)
				}
			})
		})
	}
	if !ready {
		canvas.Children(func() {
			ui.Row(c).Background(c.Theme().Surface.Alpha(.94)).Radius(8).Padding(8, 12).Gap(8).IgnoreInput(true).Children(func() {
				ui.Spinner(c).Size(15, 15)
				quiet(c, "正在读取画面…")
			})
		})
	}
}

// A second source region is drawn from the original bitmap. In particular,
// the small type is never enlarged from a screenshot of the fitted image.
func magnifierRegions(view, frame, source ui.Rect, x, y float32) (target, sample, mark ui.Rect, ok bool) {
	if view.W < 96 || view.H < 84 || frame.W <= 0 || frame.H <= 0 || x < frame.X || x > frame.X+frame.W || y < frame.Y || y > frame.Y+frame.H {
		return
	}
	u, v := framePoint(frame, x, y)
	width := min(510, view.W*.78, frame.W*2.8)
	height := min(178, view.H*.33, frame.H*2.8)
	target = ui.Rect{X: min(view.X+view.W-width-8, max(view.X+8, x-width/2)), Y: y - height - 24, W: width, H: height}
	if y < view.Y+view.H/2 {
		target.Y = y + 24
	}
	target.Y = max(view.Y+4, min(view.Y+view.H-height-4, target.Y))
	const factor = 3
	w, h := width/(factor*frame.W), height/(factor*frame.H)
	left, top := min(1-w, max(0, u-w/2)), min(1-h, max(0, v-h/2))
	area := cropBox{X: float64(left), Y: float64(top), W: float64(w), H: float64(h)}
	return target, cropRect(source, area), cropRect(frame, area), true
}

func drawMagnifier(p *ui.Painter, b *ui.Bitmap, view, frame, source ui.Rect, x, y float32) {
	target, sample, mark, ok := magnifierRegions(view, frame, source, x, y)
	if !ok {
		return
	}
	edge := ui.Hex("#f47731")
	p.Stroke(mark, ui.Hex("#ffffff"), 3, 4)
	p.Stroke(mark, edge, 3, 2)
	p.Shadow(target, 10, 0, 4, 16, 0, ui.RGBA(3, 16, 33, .35))
	p.Clip(target, 10, func() { p.ImageRegion(b, sample, target, ui.ImageOptions{}) })
	p.Stroke(target, ui.Hex("#fffaf4"), 10, 4)
	p.Stroke(target, edge, 10, 2)
}
