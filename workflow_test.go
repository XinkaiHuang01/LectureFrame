package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Drive the same UI, media workers, page model and PDF writer as a window.
// Only the OS event loop and save dialog are replaced.
func TestStudioVideoWorkflow(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	s := newStudio(ctx, locateMedia())
	defer func() { cancel(); s.wg.Wait() }()
	events := make(chan func(), 64)
	s.post = func(run func()) {
		select {
		case events <- run:
		case <-ctx.Done():
		}
	}
	sample := courseFixture(t, false)
	output := filepath.Join(t.TempDir(), "演示 课件.pdf")
	s.saveAs = func(o mygo.SaveDialogOptions) (string, error) {
		if filepath.Base(o.DefaultPath) != "课堂 演示.pdf" {
			t.Errorf("save default %q", o.DefaultPath)
		}
		return output, nil
	}
	tt := testWindow(s, 1360, 880)
	settle := func(until func() bool) {
		t.Helper()
		deadline := time.NewTimer(30 * time.Second)
		defer deadline.Stop()
		for !until() {
			select {
			case fn := <-events:
				fn()
				tt.Frame()
			case <-deadline.C:
				t.Fatalf("timeout with task %q: %v", s.busy, tt.Texts())
			}
		}
	}
	if !tt.DropFiles(176, 188, sample, filepath.Dir(sample), sample) {
		t.Fatal("file drop rejected")
	}
	settle(func() bool { return s.busy == "" })
	if s.active == nil || len(s.videos) != 1 || s.active.Mode != cropAll {
		t.Fatalf("import: %v", tt.Texts())
	}
	r := s.active
	settle(func() bool { return s.ready() || s.preview.failure != "" })
	if !s.ready() {
		t.Fatal(s.preview.failure)
	}
	if w, h := s.preview.image.Size(); w != 960 || h != 600 {
		t.Fatalf("preview %d x %d", w, h)
	}
	if r.Draft == whole {
		t.Fatal("automatic crop did not run")
	}
	mustClick(t, tt, "识别翻页")
	settle(func() bool { return s.busy == "" })
	if r.visibleCount() != 4 || r.Crop.W >= 1 || r.Selected != 0 {
		t.Fatalf("scan: %v, %v", r.Pages, tt.Texts())
	}
	mustClick(t, tt, "第 2 页")
	mustClick(t, tt, "第 4 页")
	settle(func() bool { return s.ready() && len(s.thumbs.images) >= 4 })
	if s.preview.key.at < 12 || r.Selected != 3 {
		t.Fatal("stale preview won over the new selection")
	}
	for _, b := range s.thumbs.images {
		if b == nil {
			t.Fatal("could not decode thumbnail")
		}
	}
	mustClick(t, tt, "专注预览")
	tt.Key(ui.Cmd, ui.KeyEqual)
	if s.lens.zoom <= 1 || !s.focus {
		t.Fatal("focus zoom")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyDelete)
	if r.visibleCount() != 3 {
		t.Fatal("hide failed")
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if r.visibleCount() != 4 {
		t.Fatal("undo failed")
	}
	mustClick(t, tt, "导出 PDF")
	mustClick(t, tt, "选择保存位置")
	settle(func() bool { return s.busy == "" })
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("%v, UI: %v", err, tt.Texts())
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) || bytes.Count(data, []byte("/Dest [")) != 4 || r.Dirty || r.Exported != output || s.percent.Load() != 100 {
		t.Fatalf("export failed: %s", r.Exported)
	}
	if _, err := os.Stat(sample); err != nil {
		t.Fatal("default export must keep its input")
	}
	mustClick(t, tt, "重新识别")
	tt.Key(0, ui.KeyEscape)
	if s.busy != "" || s.modal != nil || r.visibleCount() != 4 {
		t.Fatal("cancel rescan lost pages")
	}
	mustClick(t, tt, "录像列表")
	if s.current != library {
		t.Fatal("did not return to library")
	}
	mustClick(t, tt, r.Name)
	settle(func() bool { return s.ready() })
	if !s.editable() || s.active != r || r.visibleCount() != 4 {
		t.Fatal("switching recordings lost edits")
	}
}

func TestCancelledExportPreservesOutput(t *testing.T) {
	path := courseFixture(t, false)
	m := locateMedia()
	v, err := m.probe(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), "previous.pdf")
	if err := os.WriteFile(dest, []byte("previous"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	page := pdfPage{Seconds: 1, Box: pixelBox{W: v.Width, H: v.Height}}
	err = writePDFProgress(ctx, m, dest, v, []pdfPage{page, page}, func(int) { cancel() })
	if err == nil {
		t.Fatal("export should be cancelled")
	}
	if b, err := os.ReadFile(dest); err != nil || string(b) != "previous" {
		t.Fatal("lost original PDF")
	}
	if files, err := os.ReadDir(filepath.Dir(dest)); err != nil || len(files) != 1 {
		t.Fatal("left temporary file")
	}
}
