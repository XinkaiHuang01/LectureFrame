package main

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

type stage uint8

const (
	review stage = iota
	cropAll
	cropOne
	cropNumber
)

var whole = cropBox{W: 1, H: 1}

type options struct {
	Area        int // 0 = auto, 1 = full, 2 = manual
	Sensitivity int
	Hint        int
}

var sensitivities = [...]string{"relaxed", "normal", "sensitive"}
var numberKinds = [...]string{"", "status", "digit"}

type framePage struct {
	Seconds, First float64
	Hidden         bool
	// A zero value inherits the recording's crop, even if that changes later.
	Crop cropBox
}

type edit struct {
	Pages          []framePage
	Crop           cropBox
	Selected       int
	Hidden, Sorted bool
	At             float64
}

type recording struct {
	video
	options
	edit
	Mode         stage
	Draft        cropBox
	Areas        [3]cropBox
	PreviousHint int
	Started      bool
	Exported     string
	Trashed      bool
	Dirty        bool
	undo, redo   []edit
}

func newRecording(v video, config options) *recording {
	return &recording{video: v, options: config, edit: edit{Crop: whole, Selected: -1}, Draft: whole}
}

func (r *recording) snapshot() edit {
	e := r.edit
	e.Pages = slices.Clone(e.Pages)
	return e
}

func (r *recording) remember() {
	if len(r.undo) >= 32 {
		r.undo = slices.Delete(r.undo, 0, 1)
	}
	r.undo = append(r.undo, r.snapshot())
	r.redo = nil
	r.Dirty = true
}

func (r *recording) undoEdit(redo bool) bool {
	from, to := &r.undo, &r.redo
	if redo {
		from, to = to, from
	}
	if r.Mode != review || len(*from) == 0 || r.Trashed {
		return false
	}
	*to = append(*to, r.edit)
	r.edit = (*from)[len(*from)-1]
	*from = slices.Delete(*from, len(*from)-1, len(*from))
	r.Dirty = true
	return true
}

func (r *recording) visibleCount() int {
	n := 0
	for _, p := range r.Pages {
		if !p.Hidden {
			n++
		}
	}
	return n
}

func (r *recording) shown() []int {
	items := make([]int, 0, len(r.Pages))
	for i, p := range r.Pages {
		if p.Hidden == r.Hidden {
			items = append(items, i)
		}
	}
	return items
}

func (r *recording) choose(i int) {
	if i < 0 || i >= len(r.Pages) {
		r.Selected = -1
		return
	}
	r.Selected = i
	r.At = r.Pages[i].Seconds
}

func (r *recording) indexAt(t float64) int {
	return slices.IndexFunc(r.Pages, func(p framePage) bool { return p.Seconds == t })
}

func (r *recording) cropFor(i int) cropBox {
	if i >= 0 && i < len(r.Pages) && r.Pages[i].Crop.W > 0 {
		return r.Pages[i].Crop
	}
	return r.Crop
}

func (r *recording) previewCrop() cropBox {
	if r.Mode != review {
		return whole
	}
	return r.cropFor(r.indexAt(r.At))
}

func (r *recording) resetScan(results []scannedPage) {
	crops := map[float64]cropBox{}
	for _, p := range r.Pages {
		if p.Crop.W > 0 {
			crops[p.Seconds] = p.Crop
		}
	}
	r.remember()
	r.Pages = make([]framePage, len(results))
	r.Selected = -1
	r.Sorted = false
	r.Hidden = false
	for i, p := range results {
		r.Pages[i] = framePage{p.Seconds, p.First, p.Hidden, crops[p.Seconds]}
		if !p.Hidden && r.Selected < 0 {
			r.choose(i)
		}
	}
}

func (r *recording) saveFrame(replace bool) error {
	t := r.At
	if !r.validTime(t) {
		return errors.New("请选择录像中的画面。")
	}
	found := r.indexAt(t)
	if replace {
		if r.Selected < 0 || r.Hidden {
			return errors.New("请先选中要替换的课件页。")
		}
		if found == r.Selected {
			return nil
		}
		if found >= 0 {
			return errors.New("这个时刻已有课件页，请换一个画面。")
		}
		r.remember()
		r.Pages[r.Selected].Seconds = t
		return nil
	}
	if found >= 0 {
		if r.Pages[found].Hidden {
			r.remember()
			r.Pages[found].Hidden = false
		}
		r.Hidden = false
		r.choose(found)
		return nil
	}
	r.remember()
	index := len(r.Pages)
	if r.Sorted {
		if r.Selected >= 0 {
			index = r.Selected + 1
		}
	} else if next := slices.IndexFunc(r.Pages, func(p framePage) bool { return p.First > t }); next >= 0 {
		index = next
	}
	r.Pages = slices.Insert(r.Pages, index, framePage{Seconds: t, First: t})
	r.Hidden = false
	r.choose(index)
	return nil
}

func (r *recording) togglePage(i int) {
	pos := slices.Index(r.shown(), i)
	if pos < 0 {
		return
	}
	r.remember()
	r.Pages[i].Hidden = !r.Hidden
	items := r.shown()
	if r.Hidden && len(items) == 0 {
		r.Hidden = false
		r.choose(i)
		return
	}
	if len(items) == 0 {
		r.choose(-1)
		return
	}
	r.choose(items[min(pos, len(items)-1)])
}

func (r *recording) toggleHidden() {
	r.Hidden = !r.Hidden
	if items := r.shown(); len(items) > 0 {
		r.choose(items[0])
	} else {
		r.choose(-1)
	}
}

// from and to are visible indices. A hidden frame keeps its slot when the
// surrounding visible pages move, so restoring it remains predictable.
func (r *recording) reorder(from, to int) {
	items := r.shown()
	if r.Hidden || min(from, to) < 0 || max(from, to) >= len(items) || from == to {
		return
	}
	r.remember()
	move := r.Pages[items[from]]
	step := 1
	if from > to {
		step = -1
	}
	for i := from; i != to; i += step {
		r.Pages[items[i]] = r.Pages[items[i+step]]
	}
	r.Pages[items[to]] = move
	r.Sorted = true
	r.choose(items[to])
}

func (r *recording) begin(mode stage) {
	r.Draft = r.Crop
	switch mode {
	case cropOne:
		if r.Selected < 0 || r.Hidden {
			return
		}
		r.choose(r.Selected)
		r.Draft = r.cropFor(r.Selected)
	case cropNumber:
		if r.Hint == 0 {
			return
		}
		r.Draft = r.Areas[r.Hint]
		if r.Draft.W == 0 {
			r.Draft = whole
		}
	}
	r.Mode = mode
}

func (r *recording) applyCrop(inherit bool) error {
	if _, err := r.Draft.pixels(r.video); err != nil && !inherit {
		return err
	}
	switch r.Mode {
	case cropNumber:
		if r.Draft == whole {
			return errors.New("请只框选显示页码的区域。")
		}
		r.Areas[r.Hint] = r.Draft
	case cropOne:
		if r.Selected < 0 {
			return errors.New("请选择要裁切的课件页。")
		}
		crop := r.Draft
		if inherit {
			crop = cropBox{}
		}
		if r.Pages[r.Selected].Crop != crop {
			r.remember()
			r.Pages[r.Selected].Crop = crop
		}
	case cropAll:
		if r.Crop != r.Draft {
			if len(r.Pages) > 0 {
				r.remember()
			}
			r.Crop = r.Draft
		}
	}
	r.Mode = review
	return nil
}

func (r *recording) exportPages() ([]pdfPage, error) {
	var pages []pdfPage
	for i, p := range r.Pages {
		if p.Hidden {
			continue
		}
		if !r.validTime(p.Seconds) {
			return nil, fmt.Errorf("第 %d 页超出了录像时长。", len(pages)+1)
		}
		b, err := r.cropFor(i).pixels(r.video)
		if err != nil {
			return nil, fmt.Errorf("第 %d 页，%w", len(pages)+1, err)
		}
		pages = append(pages, pdfPage{Seconds: p.Seconds, Box: b})
	}
	if len(pages) == 0 || len(pages) > 3000 {
		return nil, errors.New("请选择 1 至 3000 张课件页。")
	}
	return pages, nil
}

func readTime(s string) (float64, bool) {
	parts := strings.Split(strings.TrimSpace(strings.ReplaceAll(s, "：", ":")), ":")
	if len(parts) > 3 {
		return 0, false
	}
	var result float64
	for _, part := range parts {
		if part == "" || strings.Trim(part, "0123456789.") != "" {
			return 0, false
		}
		n, err := strconv.ParseFloat(part, 64)
		if err != nil {
			return 0, false
		}
		result = result*60 + n
	}
	return result, !math.IsInf(result, 0)
}
