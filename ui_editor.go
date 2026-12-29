package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
)

type seekHold struct {
	delta float64
	next  time.Time
}

func (s *studio) toggleFocus() {
	if s.current != editor || s.busy != "" || s.active.Trashed {
		return
	}
	s.focus = !s.focus
	s.hold = seekHold{}
}

func (s *studio) editorView(c *ui.Context, w, h float32) {
	r := s.active
	s.editorHeader(c, w)
	stacked := w < 840 || (w < 1060 && h > w*1.12)
	showPages := !s.focus && !s.compact && r.Mode == review && len(r.Pages) > 0 && !r.Trashed
	pad, gap := float32(16), float32(16)
	if w < 650 || h < 640 {
		pad, gap = 8, 8
	}
	if s.focus {
		pad, gap = 0, 0
	}
	outer := w - 2*pad
	side := min(318, max(260, outer*.233))
	viewerWidth := outer
	if showPages && !stacked {
		viewerWidth -= side + gap
	}
	drawViewer := func() {
		ui.Column(c.Key("viewer")).Width(viewerWidth).Grow(1).Shrink(1).Gap(4).Children(func() {
			s.previewCanvas(c)
			if !r.Trashed {
				s.timeline(c, viewerWidth)
				if r.Mode != review || !s.focus {
					s.editActions(c, viewerWidth)
				}
			}
		})
	}
	var group ui.Element
	if stacked {
		group = ui.Column(c.Key("studio-body"))
	} else {
		group = ui.Row(c.Key("studio-wide")).AlignItems(ui.Stretch)
	}
	group.Grow(1).Shrink(1).Padding(0, pad, pad, pad).Gap(gap).Children(func() {
		drawViewer()
		if showPages {
			pane := ui.Column(c.Key("pages-pane")).Shrink(0).Radius(radiusPanel).Clip().Background(c.Theme().Surface)
			if stacked {
				pageHeight := max(138, min(h*.40, h-270-viewerWidth*.43))
				if h < 620 {
					pageHeight = 137
				}
				pane.Height(pageHeight)
			} else {
				pane.Width(side)
			}
			pane.Children(func() { s.pagePanel(c) })
		}
	})
}

func compactAction(c *ui.Context, small bool, label string, icon *ui.SVG, style buttonLook) ui.Element {
	if small {
		return action(c, "", icon, style).Size(34, 34).Padding(0).Tooltip(label).Label(label)
	}
	return action(c, label, icon, style)
}

func (s *studio) editorHeader(c *ui.Context, w float32) {
	t := c.Theme()
	r := s.active
	bar := c.TitleBar()
	left, right := max(12, bar.Left+8), max(12, bar.Right+8)
	room := w - left - right
	two := room < 580
	h := float32(58)
	if two || s.focus {
		h = 48
	}
	name := func() {
		if !s.focus {
			compactAction(c, room < 965, "录像列表", iBack, plain).OnClick(func() { s.navigate(library) })
			if room > 610 {
				divider(c)
			}
		}
		if !s.focus || room > 560 {
			ui.Column(c).Shrink(1).Grow(1).Gap(2).Children(func() {
				ink(c, r.Name, 14, 610, t.Text).SingleLine().Tooltip(r.Path)
				if room >= 770 && !s.focus {
					number(c, fmt.Sprintf("%d × %d   ·   %s", r.Width, r.Height, displayDuration(r.Duration)), 12, t.TextMuted)
				}
			})
		} else {
			ui.Spacer(c)
		}
	}
	tools := func() {
		if r.Trashed {
			return
		}
		if !s.focus {
			if room > 850 && r.Exported != "" {
				tool(c, "显示已导出的 PDF", iFolder).OnClick(func() { s.reveal(r) })
			}
			if room > 690 || two && room < 290 && w >= 450 {
				s.appearanceMenu(c)
			}
			if room > 1020 {
				tool(c, "快捷键", iKeyboard).OnClick(s.help)
			}
			tool(c, "识别设置", iAdjust).Disabled(r.Mode == cropOne || r.Mode == cropNumber).OnClick(s.scanOptions)
			if len(r.Pages) > 0 && r.Mode == review {
				label := "收起课件页"
				if s.compact {
					label = "展开课件页"
				}
				tool(c, label, iSidebar).OnClick(func() { s.compact = !s.compact; s.syncSelection() })
			}
			if two {
				ui.Spacer(c)
			} else {
				divider(c)
			}
			if r.Mode != cropOne {
				scanLabel := "识别翻页"
				if len(r.Pages) > 0 {
					scanLabel = "重新识别"
				}
				if r.Mode == cropNumber {
					scanLabel = "应用并识别"
				}
				style := filled
				if len(r.Pages) > 0 && r.Mode == review {
					style = outlined
				}
				scan := action(c, scanLabel, iScan, style).KeyShortcuts(ui.Cmd, ui.KeyEnter).
					Tooltip("应用区域并识别翻页  " + shortcut("↵")).OnClick(s.scan)
				if two {
					scan.PaddingX(8).Gap(5)
				}
			}
			if r.Mode == review {
				compactAction(c, two && w < 390, "导出 PDF", iDownload, filled).Disabled(r.visibleCount() == 0).
					KeyShortcuts(ui.Cmd, ui.KeyE).OnClick(s.exportDialog)
			}
		}
	}
	ui.Row(c.Key("editor-header")).Height(h).Padding(0, right, 0, left).Shrink(0).Gap(8).DragWindow().Children(func() {
		name()
		if s.focus && !r.Trashed {
			s.zoomButtons(c, room)
			compactAction(c, room < 300, "退出专注", iNarrow, soft).PaddingX(8).Tooltip("退出专注预览  Esc").OnClick(s.toggleFocus)
		} else if !two {
			tools()
		} else if !r.Trashed {
			if room >= 290 {
				s.appearanceMenu(c)
			}
			tool(c, "快捷键", iKeyboard).OnClick(s.help)
		}
	})
	if two && !s.focus && !r.Trashed {
		ui.Row(c).Height(46).PaddingX(10).Gap(6).Shrink(0).Children(tools)
	}
}

func (s *studio) zoomButtons(c *ui.Context, w float32) {
	v := &s.lens
	tight := s.focus && w < 250
	if tight {
		tool(c, "还原到适合窗口", iFit).Size(30, 30).OnClick(v.reset)
	} else {
		tool(c, "缩小", iOut).Tooltip("缩小  " + shortcut("−")).Disabled(v.zoom <= 1).OnClick(func() { v.zoomBy(.8) })
		label := "适应"
		if v.zoom > 1.001 || v.zoom < .999 {
			label = fmt.Sprintf("%.0f%%", v.zoom*100)
		}
		action(c, label, nil, plain).Width(54).Height(30).Padding(0).Label("适合窗口").Tooltip("还原到适合窗口  " + shortcut("0")).OnClick(v.reset)
		tool(c, "放大", iIn).Tooltip("放大  " + shortcut("+")).Disabled(v.zoom >= 16).OnClick(func() { v.zoomBy(1.25) })
	}
	iconOnly := w < 780 && (!s.focus || w < 510)
	lens := compactAction(c, iconOnly, "放大镜", iSearch, plain).Label("放大镜").Height(30).Gap(5).PaddingX(6).
		Tooltip("指向小字查看 3 倍放大图，也可按住 M").OnClick(func() { v.magnifier = !v.magnifier })
	if tight {
		lens.Width(30)
	}
	if v.magnifier {
		lens.Background(c.Theme().SurfacePressed).TextColor(c.Theme().Accent).Checked(true)
	}
	if w >= 525 {
		original := action(c, "1:1", nil, plain).Height(30).PaddingX(6).Label("原始像素").Tooltip("按原始像素查看").OnClick(v.actualSize)
		if v.pixels {
			original.Background(c.Theme().SurfacePressed).TextColor(c.Theme().Accent).Checked(true)
		}
	}
}

func (s *studio) editActions(c *ui.Context, w float32) {
	r := s.active
	if r.Mode != review {
		s.cropActions(c, w)
		return
	}
	small := w < 590
	ui.Row(c.Key("edit-bar")).Height(42).Gap(6).Shrink(0).Children(func() {
		compactAction(c, small, "添加当前画面", iPlus, soft).Tooltip("添加当前画面  A").Disabled(!s.ready()).OnClick(func() { s.saveFrame(false) })
		compactAction(c, small, "替换选中页", iRetry, plain).
			Disabled(!s.ready() || r.Selected < 0 || r.Hidden || r.Pages[r.Selected].Seconds == r.At).
			Tooltip("用当前画面替换选中页  R").OnClick(func() { s.saveFrame(true) })
		compactAction(c, small, "裁切本页", iCrop, plain).Disabled(r.Selected < 0 || r.Hidden).
			Tooltip("只调整选中页的裁切区域").OnClick(func() { s.enterCrop(cropOne) })
		compactAction(c, small, "默认裁切", iFrame, plain).Tooltip("调整所有未单独裁切的页面").OnClick(func() { s.enterCrop(cropAll) })
		ui.Spacer(c)
		if w > 710 && s.compact && len(r.Pages) > 0 {
			s.pageNavigation(c)
			divider(c)
		}
		tool(c, "撤销", iUndo).Disabled(len(r.undo) == 0).Tooltip("撤销  " + shortcut("Z")).OnClick(func() { s.undo(false) })
		tool(c, "重做", iRedo).Disabled(len(r.redo) == 0).Tooltip("重做  " + shortcut("⇧Z")).OnClick(func() { s.undo(true) })
	})
}

func (s *studio) cropActions(c *ui.Context, w float32) {
	r := s.active
	hint, label := "拖动框选课件，拖动框角可微调。", "应用默认区域"
	if r.Mode == cropOne {
		hint, label = "只调整当前页，其他页面保持不变。", "应用到本页"
	}
	if r.Mode == cropNumber {
		hint, label = "框选包含当前页和总页数的一行。", "应用页码区"
		if r.Hint == 2 {
			hint = "框选页码数字，避开周围文字。"
		}
	}
	if s.lens.hand {
		hint = "拖动平移画面，再点手形图标继续框选。"
	}
	tight := w < 520
	if w < 860 {
		ink(c, hint, 12, 430, c.Theme().TextMuted).Height(18).SingleLine().Shrink(0)
	}
	ui.Row(c.Key("crop-actions")).Height(42).Gap(6).Shrink(0).Children(func() {
		hand := tool(c, "平移画面", iHand).Disabled(s.lens.zoom <= 1).
			Tooltip("放大后切换平移或框选  H").OnClick(func() { s.lens.hand = !s.lens.hand })
		if s.lens.hand {
			hand.Background(c.Theme().SurfacePressed).TextColor(c.Theme().Accent).Checked(true)
		}
		if w >= 860 {
			quiet(c, hint).SingleLine().Shrink(1)
		}
		ui.Spacer(c)
		if r.Mode == cropAll {
			compactAction(c, tight, "自动裁切", iSpark, plain).OnClick(s.autoCrop)
		}
		if r.Mode == cropOne && r.Pages[r.Selected].Crop.W > 0 {
			compactAction(c, tight, "恢复默认", iRetry, plain).OnClick(func() { s.applyCrop(true) })
		}
		if r.Mode != cropNumber {
			compactAction(c, tight, "全画面", iFit, plain).OnClick(func() { r.Draft = whole; s.lens.reset() })
		}
		action(c, "取消", nil, plain).OnClick(s.cancelCrop)
		if tight {
			label = "应用区域"
		}
		action(c, label, iCheck, filled).PaddingX(10).OnClick(func() { s.applyCrop(false) })
	})
}

func (s *studio) seekStep(c *ui.Context, delta float64) {
	icon, label, key := iPrev, "后退 0.5 秒", "←"
	if delta > 0 {
		icon, label, key = iNext, "前进 0.5 秒", "→"
	}
	b := tool(c, label, icon).Disabled(!s.canSeek()).Tooltip(label + "  " + key + "  ·  长按连续移动")
	clicked := b.Clicked()
	if b.Pressed() && s.canSeek() {
		if s.hold.delta != delta {
			s.seek(s.active.At + delta)
			s.hold = seekHold{delta, c.Now().Add(320 * time.Millisecond)}
		} else if !c.Now().Before(s.hold.next) {
			s.seek(s.active.At + delta)
			s.hold.next = c.Now().Add(120 * time.Millisecond)
		}
		c.After(s.hold.next.Sub(c.Now()))
	} else if s.hold.delta == delta {
		s.hold = seekHold{}
	} else if clicked {
		s.seek(s.active.At + delta)
	}
}

func (s *studio) timeInput(c *ui.Context) {
	r := s.active
	t := c.Theme()
	if !s.typing {
		s.timeText = videoTime(r.At)
		s.timeBefore = s.timeText
	}
	e := textBox(ui.TextInput(c.Key("timecode"), &s.timeText), t).Height(32).Width(122).Font("monospace").
		FontSize(13).Padding(4, 6).Label("录像时间").Tooltip("输入时分秒或秒数，回车定位").Disabled(!s.canSeek())
	s.typing = e.Focused()
	if e.Submitted() || e.FocusLeft() {
		// Timestamps from the slider or decoder may contain sub-millisecond
		// precision. Merely focusing the rounded display must not change frames.
		if s.timeText != s.timeBefore {
			if seconds, ok := readTime(s.timeText); ok {
				s.seek(seconds)
			} else {
				s.say("请输入秒数，或使用 时:分:秒 格式。")
			}
		}
		s.timeText = videoTime(r.At)
		s.timeBefore = s.timeText
		if e.Submitted() {
			s.focusCanvas = true
		}
	}
}

func (s *studio) timeline(c *ui.Context, w float32) {
	r := s.active
	t := c.Theme()
	if r.Mode != cropOne {
		value := r.At
		last := max(.00001, r.Duration-.001)
		seek := ui.SliderBase(c.Key("timeline"), &value, 0, last).Height(26).PaddingX(6).Shrink(0).Cursor(ui.CursorPointer).
			Label("录像进度").Value(videoTime(r.At)).Description("拖动预览录像。每个标记代表一张课件页。")
		if seek.Changed() {
			s.seek(value)
		}
		if x, _, over := seek.PointerPosition(); over {
			length := max(1, seek.Bounds().W-12)
			at := unit((x - 6) / length)
			number(c, videoTime(float64(at)*last), 12, t.Surface).Font("monospace").Padding(4, 8).Radius(6).Background(t.Text).
				AttachTo(seek, ui.AnchorTopLeft, ui.AnchorBottom).Translate(min(length-48, max(54, x)), -2).IgnoreInput(true).AccessHidden(true)
		}
		seek.Draw(func(p *ui.Painter, b ui.Rect) {
			width, y := max(1, b.W-12), b.Y+b.H/2
			x := b.X + 6
			head := x + width*unit(float32(r.At/last))
			p.Fill(ui.Rect{X: x, Y: y - 2, W: width, H: 4}, t.TextMuted.Alpha(.25), 2)
			p.Fill(ui.Rect{X: x, Y: y - 2, W: head - x, H: 4}, t.Accent, 2)
			for i, page := range r.Pages {
				if page.Hidden != r.Hidden {
					continue
				}
				pos := x + width*float32(page.Seconds/r.Duration)
				color := t.Accent
				if i == r.Selected {
					color = ui.Hex("#ef742d")
				}
				p.Fill(ui.Rect{X: pos - 1.6, Y: y - 7, W: 3.2, H: 14}, color, 1)
			}
			p.Fill(ui.Rect{X: head - 6, Y: y - 6, W: 12, H: 12}, ui.Hex("#f47932"), 6)
			p.Stroke(ui.Rect{X: head - 6, Y: y - 6, W: 12, H: 12}, t.Surface, 6, 1.5)
		})
	}
	small := w < 500 && !s.focus
	controls := func() {
		if r.Mode != cropOne {
			s.seekStep(c, -.5)
			s.timeInput(c)
			s.seekStep(c, .5)
			if w > 660 || small || s.focus && w >= 330 {
				number(c, "/  "+displayDuration(r.Duration), 12, t.TextMuted)
			}
		} else {
			number(c, videoTime(r.At), 13, t.TextMuted)
		}
	}
	if small {
		ui.Row(c).Height(34).Center().Gap(4).Shrink(0).Children(controls)
	}
	ui.Row(c.Key("preview-tools")).Height(36).Shrink(0).Gap(4).Children(func() {
		if !small {
			controls()
		}
		ui.Spacer(c)
		if r.Mode != review && (w > 705 || small && w >= 350) {
			if box, err := r.Draft.pixels(r.video); err == nil {
				number(c, fmt.Sprintf("%d × %d", box.W, box.H), 12, t.TextMuted).Margin(0, 8)
			}
		} else if !s.focus && r.Mode == review && (w > 630 || small) {
			if i := indexOf(r.shown(), r.indexAt(r.At)); i >= 0 {
				label := fmt.Sprintf("当前第 %d 页", i+1)
				if r.Hidden {
					label = fmt.Sprintf("隐藏 %d", i+1)
				}
				number(c, label, 13, t.Accent).Margin(0, 8)
			}
		}
		if !s.focus {
			s.zoomButtons(c, w)
			divider(c)
			compactAction(c, w < 610, "专注预览", iWide, soft).Height(32).PaddingX(8).Tooltip("收起工具栏和课件页  F").OnClick(s.toggleFocus)
		} else if r.Mode == review && len(r.Pages) > 0 && w >= 448 {
			s.pageNavigation(c)
		}
	})
}

func (s *studio) pageNavigation(c *ui.Context) {
	r := s.active
	items := r.shown()
	i := indexOf(items, r.Selected)
	tool(c, "上一页", iUp).Disabled(i <= 0).OnClick(func() { s.selectRelative(-1, false) })
	number(c, fmt.Sprintf("%d / %d", i+1, len(items)), 13, c.Theme().TextMuted)
	tool(c, "下一页", iDown).Disabled(i+1 >= len(items)).OnClick(func() { s.selectRelative(1, false) })
}
