package main

import (
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func mustClick(t *testing.T, w *ui.Tester, label string) {
	t.Helper()
	if err := w.Click(label); err != nil {
		t.Fatal(err)
	}
}
func bounds(t *testing.T, tt *ui.Tester, label string) ui.Rect {
	t.Helper()
	b, ok := tt.Find(label)
	if !ok || b.W <= 0 || b.H <= 0 {
		t.Fatalf("%q missing in %v", label, tt.Texts())
	}
	return b
}

func TestEditing(t *testing.T) {
	s := testStudio()
	r := s.active
	tt := testWindow(s, 1180, 810)
	mustClick(t, tt, "第 2 页")
	if r.Selected != 1 || r.At != 132.125 {
		t.Fatalf("row click: %d or %f", r.Selected, r.At)
	}
	tt.Key(0, ui.KeyDown)
	if r.Selected != 2 || r.At != 317.45 {
		t.Fatalf("keyboard: %d or %f", r.Selected, r.At)
	}
	tt.Key(ui.Alt, ui.KeyDown)
	if r.Selected != 4 || r.At != 317.45 || !r.Sorted {
		t.Fatalf("sort: %d, %f", r.Selected, r.At)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if r.Selected != 2 || r.Sorted {
		t.Fatalf("undo: %d", r.Selected)
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	if r.Selected != 4 || !r.Sorted {
		t.Fatal("redo failed")
	}
	tt.Key(0, ui.KeyDelete)
	tt.KeyRepeat(0, ui.KeyDelete)
	if !r.Pages[4].Hidden || r.visibleCount() != 10 {
		t.Fatalf("delete or repeat: %d", r.visibleCount())
	}
	mustClick(t, tt, "已隐藏 4")
	if !r.Hidden || r.Selected != 3 {
		t.Fatalf("hidden selection %d", r.Selected)
	}
	mustClick(t, tt, "恢复画面 2")
	if r.Pages[4].Hidden || r.visibleCount() != 11 {
		t.Fatal("restore failed")
	}
	mustClick(t, tt, "课件页 11")
	mustClick(t, tt, "隐藏第 2 页")
	if !r.Pages[1].Hidden || r.Selected != 2 {
		t.Fatalf("hide button changed wrong row: %d", r.Selected)
	}
	mustClick(t, tt, "撤销")
	if r.Pages[1].Hidden {
		t.Fatal("undo of hide")
	}
	mustClick(t, tt, "第 1 页")
	first := r.Pages[0]
	a, b := bounds(t, tt, "第 1 页"), bounds(t, tt, "第 4 页")
	tt.Press(a.X+12, a.Y+a.H/2)
	tt.Move(a.X+13, a.Y+a.H+15)
	tt.Move(b.X+13, b.Y+5)
	tt.Release(b.X+13, b.Y+5)
	if r.Pages[2] != first || r.Selected != 2 {
		t.Fatalf("drag and drop selected %d, pages %v", r.Selected, r.Pages[:5])
	}
}

func TestSeekAndPreview(t *testing.T) {
	s := testStudio()
	r := s.active
	tt := testWindow(s, 1440, 900)
	r.At = 234.56789
	mustClick(t, tt, "录像时间")
	mustClick(t, tt, "适合窗口")
	if r.At != 234.56789 {
		t.Fatalf("leaving an unedited time field rounded the timestamp to %v", r.At)
	}
	mustClick(t, tt, "录像时间")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("23")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if r.At != 234.56789 {
		t.Fatalf("cancelled entry changed time to %v", r.At)
	}
	before := r.At
	mustClick(t, tt, "前进 0.5 秒")
	if r.At != before+.5 {
		t.Fatalf("step moved by %f", r.At-before)
	}
	tt.Key(0, ui.KeyLeft)
	if r.At != before {
		t.Fatalf("key moved to %f", r.At)
	}
	b := bounds(t, tt, "后退 0.5 秒")
	tt.Press(b.X+10, b.Y+10)
	tt.Advance(370 * time.Millisecond)
	tt.Advance(160 * time.Millisecond)
	held := r.At
	tt.Release(b.X+10, b.Y+10)
	tt.Advance(time.Second)
	if before-held < 1.5 || r.At != held {
		t.Fatalf("held button: %f -> %f -> %f", before, held, r.At)
	}
	mustClick(t, tt, "录像时间")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("00:03:02.125")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if r.At != 182.125 {
		t.Fatalf("time entry read %q -> %f", s.timeText, r.At)
	}
	tt.Key(0, ui.KeyRight)
	if r.At != 182.625 {
		t.Fatalf("time editor did not release keyboard focus: %f", r.At)
	}
	b = bounds(t, tt, "录像进度")
	tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
	if math.Abs(r.At-r.Duration/2) > 2 {
		t.Fatalf("timeline: %f", r.At)
	}
	// Stand in for the next asynchronous full-resolution decode.
	s.preview.key = fullFrame(r)
	tt.Frame()
	tt.Key(0, ui.KeyA)
	if len(r.Pages) != 15 || r.Selected < 0 {
		t.Fatal("add frame")
	}
	tt.Key(0, ui.KeyRight)
	s.preview.key = fullFrame(r)
	tt.Frame()
	tt.Key(0, ui.KeyR)
	if r.Pages[r.Selected].Seconds != r.At {
		t.Fatal("replace selected page")
	}
	box := bounds(t, tt, "录像预览")
	if box.W < 1050 || box.H < 600 {
		t.Fatalf("preview too small: %v", box)
	}
	x, y := box.X+box.W*.6, box.Y+box.H*.54
	tt.ClickAt(x, y)
	tt.ClickAt(x, y)
	if s.lens.zoom != 2.5 {
		t.Fatalf("double click zoom=%f", s.lens.zoom)
	}
	prev := s.lens.cx
	tt.Press(x, y)
	tt.Move(x+50, y+50)
	tt.Release(x+50, y+50)
	if prev == s.lens.cx {
		t.Fatal("drag did not pan")
	}
	tt.Key(ui.Cmd, ui.Key0)
	if s.lens.zoom != 1 {
		t.Fatal("fit")
	}
	// Tester.Scroll models a continuous trackpad, not a mouse wheel.
	mustClick(t, tt, "放大")
	prevY := s.lens.cy
	tt.Scroll(x, y, 0, 45)
	if s.lens.zoom <= 1 || prevY == s.lens.cy {
		t.Fatal("trackpad pan")
	}
	mustClick(t, tt, "原始像素")
	if math.Abs(float64(s.lens.geometry().W-1920)) > 1 {
		t.Fatalf("pixel zoom %v", s.lens.geometry())
	}
	mustClick(t, tt, "专注预览")
	tt.SetSize(1013, 656)
	tt.Frame()
	if b := s.lens.geometry(); !s.lens.pixels || !near(b.W, 1920) || !near(b.H, 1080) || b.X != float32(int(b.X)) || b.Y != float32(int(b.Y)) {
		t.Fatalf("focus or resize lost pixel alignment: %v", b)
	}
	tt.SetSize(1440, 900)
	tt.Frame()
	mustClick(t, tt, "适合窗口")
	if s.lens.pixels {
		t.Fatal("fit did not leave pixel mode")
	}
	if !s.focus || s.lens.geometry().W < 1380 {
		t.Fatalf("focus preview %v", s.lens.geometry())
	}
	tt.Key(0, ui.KeyEscape)
	if s.focus || s.current != editor {
		t.Fatal("escape focus")
	}
}

func TestCropAndDialogs(t *testing.T) {
	s := testStudio()
	r := s.active
	tt := testWindow(s, 1160, 800)
	mustClick(t, tt, "裁切本页")
	if r.Mode != cropOne {
		t.Fatal("expected individual crop")
	}
	target := bounds(t, tt, "录像预览")
	frame := s.lens.geometry()
	startX, startY := target.X+frame.X, target.Y+frame.Y
	tt.Press(startX+frame.W*.08, startY+frame.H*.1)
	tt.Move(startX+frame.W*.84, startY+frame.H*.9)
	tt.Release(startX+frame.W*.84, startY+frame.H*.9)
	if math.Abs(r.Draft.W-.76) > .002 || math.Abs(r.Draft.H-.8) > .002 {
		t.Fatalf("draw crop: %+v", r.Draft)
	}
	mustClick(t, tt, "应用到本页")
	if r.previewCrop().W == 1 || r.Crop != whole {
		t.Fatal("individual crop missing")
	}
	mustClick(t, tt, "裁切本页")
	mustClick(t, tt, "恢复默认")
	if r.Pages[r.Selected].Crop.W != 0 {
		t.Fatal("restore default crop")
	}
	mustClick(t, tt, "识别设置")
	mustClick(t, tt, "较高")
	mustClick(t, tt, "状态栏")
	mustClick(t, tt, "框选页码区")
	if s.modal != nil || r.Hint != 1 || r.Sensitivity != 2 || r.Mode != cropNumber {
		t.Fatalf("options: %+v / %d", r.options, r.Mode)
	}
	tt.Key(0, ui.KeyEscape)
	if r.Hint != 0 || r.Mode != review {
		t.Fatal("cancel hint")
	}
	original := r.snapshot()
	mustClick(t, tt, "重新识别")
	if s.modal == nil {
		t.Fatal("rescan did not ask for confirmation")
	}
	tt.Key(0, ui.KeyEscape)
	if s.modal != nil || !reflect.DeepEqual(original, r.edit) {
		t.Fatal("cancel rescan")
	}
	tt.Key(ui.Cmd, ui.KeyE)
	if s.modal == nil || s.modal.trash {
		t.Fatal("export trash default")
	}
	mustClick(t, tt, "保存成功后将原录像移至"+trashName())
	if !s.modal.trash {
		t.Fatal("trash checkbox")
	}
	mustClick(t, tt, "取消")
	tt.Key(ui.Cmd, ui.KeyE)
	if s.modal.trash {
		t.Fatal("must opt into trash each time")
	}
	tt.Key(0, ui.KeyEscape)
	ctx := s.startTask("正在识别翻页")
	tt.Frame()
	tt.Key(0, ui.KeyDelete)
	if !reflect.DeepEqual(original, r.edit) {
		t.Fatal("background changed recording")
	}
	tt.Key(0, ui.KeyEscape)
	if ctx.Err() == nil {
		t.Fatal("escape did not stop processing")
	}
	s.finishTask()
}

func TestHomeAndLibrary(t *testing.T) {
	s := testStudio()
	s.navigate(desk)
	tt := testWindow(s, 1180, 810)
	mustClick(t, tt, "手动框选")
	mustClick(t, tt, "较低")
	mustClick(t, tt, "独立数字")
	if s.defaults != (options{2, 0, 2}) {
		t.Fatalf("options: %+v", s.defaults)
	}
	mustClick(t, tt, "恢复默认")
	mustClick(t, tt, "外观")
	mustClick(t, tt, "夜间")
	if s.appearance != mygo.ThemeDark {
		t.Fatal("dark mode")
	}
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("诱导")
	if s.current != library || s.search != "诱导" {
		t.Fatalf("search %q", s.search)
	}
	if _, ok := tt.Find(s.videos[3].Name); ok {
		t.Fatal("unfiltered recording")
	}
	mustClick(t, tt, s.videos[2].Name)
	if s.current != editor || s.active != s.videos[2] || s.active.Mode != cropAll {
		t.Fatal("open recording")
	}
	mustClick(t, tt, "录像列表")
	if s.current != library {
		t.Fatal("back to list")
	}
}
