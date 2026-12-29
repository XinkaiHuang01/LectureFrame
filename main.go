package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type screen int

const (
	desk screen = iota
	library
	editor
)

type studio struct {
	ctx                      context.Context
	wg                       sync.WaitGroup
	win                      *mygo.Window
	post                     func(func())
	saveAs                   func(mygo.SaveDialogOptions) (string, error)
	media                    mediaTools
	appearance               mygo.ThemeSource
	lastDark, confirmedClose bool
	current                  screen
	defaults                 options
	videos                   []*recording
	active                   *recording
	libraryList, pageList    ui.ListState
	search                   string
	focusSearch              bool
	compact, focus           bool
	typing, focusCanvas      bool
	timeText, timeBefore     string
	pageIndex                int
	notice                   ui.Toast
	modal                    *dialog
	busy                     string
	cancel                   context.CancelFunc
	percent                  atomic.Int32
	preview                  previewState
	lens                     viewport
	hold                     seekHold
	thumbs                   thumbnailCache
}

func newStudio(ctx context.Context, m mediaTools) *studio {
	return &studio{ctx: ctx, media: m, saveAs: mygo.Dialog.Save, appearance: mygo.ThemeSystem, defaults: options{Sensitivity: 1}}
}

func locateMedia() mediaTools {
	exe, _ := os.Executable()
	exeDir := filepath.Dir(exe)
	dirs := []string{filepath.Join(exeDir, "bin")}
	if filepath.Base(exeDir) == "MacOS" && filepath.Base(filepath.Dir(exeDir)) == "Contents" {
		dirs = []string{filepath.Join(exeDir, "..", "Helpers")}
	} else if _, err := os.Stat("go.mod"); err == nil {
		dirs = append(dirs, filepath.Join("build", "dev", "Helpers"), filepath.Join("resources", "bin"))
	}
	if override := os.Getenv("LECTUREFRAME_BIN"); override != "" {
		return mediaTools{filepath.Join(override, executableName("ffmpeg")), filepath.Join(override, executableName("ffprobe"))}
	}
	for _, dir := range dirs {
		m := mediaTools{filepath.Join(dir, executableName("ffmpeg")), filepath.Join(dir, executableName("ffprobe"))}
		if info, err := os.Stat(m.FFmpeg); err == nil && info.Mode().IsRegular() {
			return m
		}
	}
	// Source builds can also use an FFmpeg installation on PATH.
	return mediaTools{executableName("ffmpeg"), executableName("ffprobe")}
}

func preferenceFile() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "LectureFrame", "appearance")
}

func (s *studio) setAppearance(mode mygo.ThemeSource) {
	s.appearance = mode
	if s.win == nil {
		return
	}
	mygo.Theme.SetSource(mode)
	path := preferenceFile()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err == nil {
		if err = os.WriteFile(path, []byte(mode), 0600); err == nil {
			return
		}
	}
	s.say("外观已切换，本次设置未能保存。")
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := newStudio(ctx, locateMedia())
	mygo.App.WhenReady(func() {
		saved, _ := os.ReadFile(preferenceFile())
		if mode := mygo.ThemeSource(saved); mode == mygo.ThemeDark || mode == mygo.ThemeLight {
			s.appearance = mode
			mygo.Theme.SetSource(mode)
		}
		screen := mygo.Screen.PrimaryDisplay().WorkArea
		s.win = mygo.NewWindow(mygo.WindowOptions{
			Title: "LectureFrame", Width: min(1360, max(320, screen.Width-64)), Height: min(900, max(520, screen.Height-48)),
			MinWidth: 320, MinHeight: 520, Content: ui.View(s.view),
			TitleBarStyle: mygo.TitleBarHidden, TrafficLightPosition: &mygo.Point{X: 21, Y: 25}, TitleBarHeight: 44,
			StateKey: "lectureframe-studio", BackgroundColor: "light-dark(#f8f8f6, #0d1421)",
		})
		s.post = s.win.Update
		s.win.OnClose(s.beforeClose)
		s.win.OnClosed(cancel)
		s.installMenu()
	})
	mygo.App.OnWillQuit(func(_ *mygo.QuitEvent) { cancel() })
	if err := mygo.App.Run(); err != nil {
		log.Print(err)
	}
	cancel()
	s.wg.Wait()
}

// All UI state is owned by the window. Workers get value copies and a
// cancellation context. No view elements or frame contexts escape a build.
func async[T any](s *studio, work func() (T, error), done func(T, error)) {
	if s.post == nil || s.ctx.Err() != nil {
		return
	}
	s.wg.Go(func() {
		value, err := work()
		if s.ctx.Err() == nil {
			s.post(func() {
				if s.ctx.Err() == nil {
					done(value, err)
				}
			})
		}
	})
}

func (s *studio) say(msg string) { s.notice = ui.Toast{ID: "result", Title: msg} }
func (s *studio) failed(err error) {
	if err == nil {
		return
	}
	if errors.Is(err, context.Canceled) {
		s.say("已取消。")
		return
	}
	s.notice = ui.Toast{ID: "result", Title: err.Error(), Type: "error", Timeout: 7 * time.Second}
}

func (s *studio) startTask(label string) context.Context {
	s.busy = label
	s.hold = seekHold{}
	s.percent.Store(0)
	ctx, cancel := context.WithCancel(s.ctx)
	s.cancel = cancel
	return ctx
}

func (s *studio) finishTask() {
	if s.cancel != nil {
		s.cancel()
	}
	s.cancel = nil
	s.busy = ""
}

func (s *studio) navigate(to screen) {
	if s.busy != "" || s.modal != nil {
		return
	}
	if to == editor && s.active == nil {
		return
	}
	s.current = to
	s.focus = false
	s.hold = seekHold{}
	s.focusSearch = false
	s.typing = false
	s.focusCanvas = false
	if to != editor {
		s.preview.clear()
		s.thumbs.clear()
	}
}

func (s *studio) open(r *recording) {
	if s.busy != "" || r == nil {
		return
	}
	s.active = r
	s.navigate(editor)
	s.compact = false
	s.pageList = ui.ListState{}
	s.thumbs.clear()
	s.lens.reset()
	s.preview.clear()
	s.syncSelection()
	if !r.Started {
		r.Started = true
		if r.Area != 1 {
			r.begin(cropAll)
		}
		if r.Area == 0 && s.post != nil {
			s.autoCrop()
		}
	}
}

func (s *studio) canSeek() bool {
	return s.current == editor && s.active != nil && !s.active.Trashed && s.busy == "" && s.active.Mode != cropOne
}

func (s *studio) seek(t float64) {
	if !s.canSeek() {
		return
	}
	r := s.active
	r.At = max(0, min(t, r.Duration-.001))
}

func (s *studio) syncSelection() {
	r := s.active
	s.pageIndex = indexOf(r.shown(), r.Selected)
	s.pageList.Choose(s.pageIndex)
	if s.pageIndex >= 0 {
		s.pageList.ScrollIntoView(s.pageIndex)
	}
}

func (s *studio) selectRelative(delta int, reorder bool) {
	r := s.active
	if !s.editable() {
		return
	}
	items := r.shown()
	if len(items) == 0 {
		return
	}
	from := indexOf(items, r.Selected)
	to := max(0, min(len(items)-1, from+delta))
	if reorder {
		r.reorder(from, to)
	} else {
		r.choose(items[to])
	}
	s.syncSelection()
}

func (s *studio) editable() bool {
	return s.current == editor && s.active != nil && !s.active.Trashed && s.busy == "" && s.active.Mode == review
}

func indexOf(items []int, value int) int {
	for i, v := range items {
		if v == value {
			return i
		}
	}
	return -1
}

func (s *studio) saveFrame(replace bool) {
	if !s.editable() || !s.ready() {
		return
	}
	if err := s.active.saveFrame(replace); err != nil {
		s.failed(err)
		return
	}
	s.compact = false
	s.syncSelection()
}

func (s *studio) undo(redo bool) {
	if s.editable() && s.active.undoEdit(redo) {
		s.syncSelection()
	}
}

func (s *studio) enterCrop(mode stage) {
	if s.busy != "" || s.active.Trashed {
		return
	}
	s.active.begin(mode)
	s.lens.reset()
}

func (s *studio) cancelCrop() {
	r := s.active
	if r.Mode == cropNumber && r.Areas[r.Hint].W == 0 {
		r.Hint = r.PreviousHint
	}
	r.Mode = review
	s.lens.reset()
}

func (s *studio) applyCrop(inherit bool) bool {
	if s.busy != "" {
		return false
	}
	if err := s.active.applyCrop(inherit); err != nil {
		s.failed(err)
		return false
	}
	s.lens.reset()
	return true
}

func (s *studio) autoCrop() {
	r := s.active
	if s.busy != "" || r == nil || r.Mode != cropAll {
		return
	}
	v := r.video
	ctx := s.startTask("正在查找课件边框")
	async(s, func() (cropBox, error) { return s.media.autoCrop(ctx, v) }, func(crop cropBox, err error) {
		s.finishTask()
		if err != nil {
			s.failed(err)
			return
		}
		r.Draft = crop
		s.lens.reset()
	})
}

func (s *studio) scan() {
	if s.current != editor || s.busy != "" || s.active.Trashed {
		return
	}
	r := s.active
	if r.Mode == cropOne {
		return
	}
	if r.Mode != review && !s.applyCrop(false) {
		return
	}
	if r.Hint != 0 && r.Areas[r.Hint].W == 0 {
		r.PreviousHint = 0
		s.enterCrop(cropNumber)
		s.say("请先框选录像中的页码。")
		return
	}
	if len(r.Pages) > 0 {
		s.confirm("重新识别翻页？", "识别完成后将替换当前页序和隐藏状态。取消或识别失败时保留现有课件页。", "重新识别", s.runScan)
	} else {
		s.runScan()
	}
}

type scanResult struct {
	pages  []scannedPage
	notice string
}

func (s *studio) runScan() {
	if !s.editable() {
		return
	}
	r := s.active
	v, config := r.video, r.options
	box, err := r.Crop.pixels(v)
	if err != nil {
		s.failed(err)
		return
	}
	var area pixelBox
	if config.Hint > 0 {
		if area, err = r.Areas[config.Hint].pixels(v); err != nil {
			s.failed(err)
			return
		}
	}
	ctx := s.startTask("正在识别翻页")
	s.focus = false
	s.compact = false
	async(s, func() (scanResult, error) {
		var reader *pageReader
		var result scanResult
		fallback := func(error) { result.notice = "页码识别不可用，已根据画面变化判断翻页。" }
		if config.Hint > 0 {
			var e error
			reader, e = newPageReader(s.media, area, numberKinds[config.Hint])
			if e != nil {
				fallback(e)
			}
		}
		level := scanSettings[sensitivities[config.Sensitivity]]
		progress := func(f float64) { s.percent.Store(int32(f * 100)) }
		pages, e := s.media.detectPages(ctx, v, box, level, progress, area, reader, fallback)
		result.pages = pages
		if ctx.Err() != nil {
			return result, ctx.Err()
		}
		return result, e
	}, func(result scanResult, err error) {
		if err == nil {
			err = ctx.Err()
		}
		s.finishTask()
		if err != nil {
			s.failed(err)
			return
		}
		r.resetScan(result.pages)
		s.lens.reset()
		s.syncSelection()
		if result.notice != "" {
			s.say(result.notice)
		} else {
			n := r.visibleCount()
			label := fmt.Sprintf("已识别 %d 页，按首次出现排序。", n)
			if hidden := len(r.Pages) - n; hidden > 0 {
				label += fmt.Sprintf("另有 %d 张隐藏画面可恢复。", hidden)
			}
			s.say(label)
		}
	})
}

// The list is scoped to this window. Give the user a chance to export edits
// before its recordings are released, including on a system Quit command.
func (s *studio) beforeClose(ev *mygo.CloseEvent) {
	if s.confirmedClose {
		return
	}
	dirty := false
	for _, r := range s.videos {
		if r.Dirty && !r.Trashed {
			dirty = true
			break
		}
	}
	if !dirty && s.busy == "" {
		return
	}
	ev.PreventDefault()
	if s.modal != nil {
		return
	}
	message := "本次选页和裁切尚未全部导出，退出后会丢失。原录像和已保存的 PDF 会保留。"
	if s.busy != "" {
		message = "退出将中止当前任务并丢弃尚未导出的选页和裁切。"
	}
	s.confirm("退出 LectureFrame？", message, "退出", func() {
		s.confirmedClose = true
		s.stopWork()
		mygo.App.Quit()
	})
	s.win.Invalidate()
}
