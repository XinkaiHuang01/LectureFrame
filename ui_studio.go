package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func revealFile(path string) { mygo.Shell.ShowItemInFolder(path) }

func (s *studio) view(c *ui.Context) {
	dark := s.appearance == mygo.ThemeDark || (s.appearance == mygo.ThemeSystem && c.Theme().Dark)
	if s.focus {
		dark = true
	}
	if s.lastDark != dark {
		c.DisableAnimations()
		s.lastDark = dark
	}
	c.SetTheme(inkTheme(dark, c.Preferences()))
	s.shortcuts(c)
	w, h := c.Size()
	root := ui.Column(c).Fill().Background(c.Theme().Background)
	canDrop := s.modal == nil && s.busy == ""
	over := canDrop && root.FileDragOver()
	if canDrop {
		if files := root.DroppedFiles(); len(files) > 0 {
			s.drop(files)
		}
	}
	root.Children(func() {
		if s.current == editor && s.active != nil {
			s.editorView(c, w, h)
		} else {
			s.header(c, w)
			if s.current == library {
				s.libraryView(c, w, h)
			} else {
				s.home(c, w, h)
			}
		}
		if over {
			t := c.Theme()
			ui.Column(c).Absolute().Top(12).Bottom(12).Left(12).Right(12).Center().IgnoreInput(true).
				Background(t.Background.Alpha(.96)).Border(2, t.Accent).BorderStyle(ui.BorderDashed).Radius(radiusPanel).Gap(12).Children(func() {
				ui.Icon(c, iImport).FontSize(44).TextColor(t.Accent)
				heading(c, "松开以导入录像")
				quiet(c, "可同时添加多个视频或文件夹")
			})
		}
		if s.busy != "" {
			c.After(100 * time.Millisecond)
			ui.Overlay(c, func() { s.progressOverlay(c, w) })
		}
	})
	if s.notice.Title != "" {
		c.AddToast(s.notice)
		s.notice = ui.Toast{}
	}
	s.dialogView(c)
}

func (s *studio) header(c *ui.Context, w float32) {
	t := c.Theme()
	bar := c.TitleBar()
	left, right := max(16, bar.Left+12), max(16, bar.Right+12)
	room := w - left - right
	two := room < 502
	brandName := room >= 565 || two && room >= 252
	height := float32(64)
	if two {
		height = 50
	}
	ui.Row(c.Key("title")).Height(height).Shrink(0).Padding(0, right, 0, left).DragWindow().Gap(8).Children(func() {
		ui.Image(c, brand).Size(28, 28).TextColor(t.Accent)
		if brandName {
			ink(c, "LectureFrame", 19, 720, t.Text).LetterSpacing(-.7).SingleLine()
		}
		ui.Spacer(c)
		if !two {
			s.navigation(c, false, w/2 >= max(left+172, right+154)+130)
			ui.Spacer(c)
		}
		s.appearanceMenu(c)
		if room >= 150 {
			divider(c)
		}
		if room >= 790 {
			dot(c, t.Success)
			ink(c, "本机处理", 13, 500, t.TextMuted).SingleLine()
		}
		tool(c, "快捷键", iKeyboard).OnClick(s.help)
	})
	if two {
		s.navigation(c, true, false)
	}
}

func (s *studio) navigation(c *ui.Context, full, centered bool) {
	t := c.Theme()
	nav := ui.Row(c.Key("navigation")).Radius(radiusGroup).Padding(4).Shrink(0).Gap(4).Background(t.Text.Alpha(.055))
	if full {
		w, _ := c.Size()
		nav.Margin(0, deskMargin(w), 8, deskMargin(w))
	}
	if centered {
		nav.Attach(ui.AnchorCenter, ui.AnchorCenter)
	}
	nav.Children(func() {
		for _, tab := range []struct {
			to    screen
			label string
			icon  *ui.SVG
			key   ui.Key
		}{
			{desk, "取帧台", iFrame, ui.Key1}, {library, "录像列表", iLibrary, ui.Key2},
		} {
			b := ui.ButtonBase(c.Key(tab.to)).Height(32).Radius(radiusControl).Gap(8).PaddingX(16).Role(ui.RoleButton).Label(tab.label).KeyShortcuts(ui.Cmd, tab.key).TextColor(t.TextMuted)
			if full {
				b.Grow(1)
			}
			if s.current == tab.to {
				bg := t.Surface
				if t.Dark {
					bg = t.SurfacePressed
				}
				b.Background(bg).TextColor(t.Accent).Current(ui.CurrentPage).Shadow(0, 1, 4, 0, ui.RGBA(4, 28, 48, .1))
			} else if b.Hovered() {
				b.TextColor(t.Text).Background(t.Surface.Alpha(.45))
			}
			b.Transition(hoverMotion).OnClick(func() { s.navigate(tab.to) }).Children(func() {
				ui.Icon(c, tab.icon).FontSize(actionIcon)
				ui.Text(c, tab.label).FontSize(14).FontWeight(540).SingleLine()
			})
		}
	})
}

func (s *studio) progressOverlay(c *ui.Context, w float32) {
	t := c.Theme()
	progress := s.percent.Load()
	back := ui.Box(c.Key("busy")).Absolute().Left(0).Top(0).Right(0).Bottom(0).Center().Modal().Background(ui.RGBA(10, 23, 42, .24))
	if back.OverlayShortcut(0, ui.KeyEscape) {
		s.stopWork()
	}
	back.Children(func() {
		ui.Column(c).Width(min(370, w-28)).Radius(radiusPanel).Background(t.Surface).Padding(20).Gap(14).
			Shadow(0, 6, 24, 0, ui.RGBA(4, 22, 52, .15)).Children(func() {
			ui.Row(c).Gap(10).Children(func() {
				ui.Spinner(c).Size(18, 18).TextColor(t.Accent)
				ink(c, s.busy, 15, 620, t.Text).SingleLine()
				ui.Spacer(c)
				if s.busy != "正在查找课件边框" {
					number(c, fmt.Sprintf("%d%%", progress), 14, t.Accent)
				}
			})
			if s.busy != "正在查找课件边框" {
				ui.Progress(c, float64(progress)/100).Height(5).Label(s.busy)
			}
			ui.Row(c).Gap(8).Children(func() {
				if s.active != nil && s.current == editor && s.busy != "正在导入录像" {
					quiet(c, s.active.Name).Grow(1).SingleLine()
				} else {
					ui.Spacer(c)
				}
				action(c, "取消", nil, outlined).Disabled(s.cancel == nil).OnClick(s.stopWork)
			})
		})
	})
}

func (s *studio) libraryView(c *ui.Context, w, h float32) {
	t := c.Theme()
	small := w < 670
	width := deskWidth(w)
	needle := strings.ToLower(strings.TrimSpace(s.search))
	var filtered []*recording
	for i := len(s.videos) - 1; i >= 0; i-- {
		if strings.Contains(strings.ToLower(s.videos[i].Name), needle) {
			filtered = append(filtered, s.videos[i])
		}
	}
	search := func() {
		field := textBox(ui.TextInput(c.Key("search"), &s.search), t).Placeholder("搜索录像名称").Label("搜索录像").Height(38)
		if small {
			field.Shrink(0)
		} else {
			field.Width(min(318, width*.35))
		}
		if s.focusSearch {
			field.Focus()
			s.focusSearch = false
		}
	}
	ui.Column(c).Width(width).AlignSelf(ui.Center).Grow(1).Padding(12, 0, 20, 0).Gap(16).Children(func() {
		ui.Row(c).Height(40).Gap(12).Shrink(0).Children(func() {
			serif(c, "录像列表", 26, t.Text)
			if w > 460 {
				quiet(c, fmt.Sprintf("共 %d 段", len(filtered)))
			}
			ui.Spacer(c)
			if !small {
				search()
			}
			action(c, "导入录像", iPlus, filled).Height(38).OnClick(func() { s.choose(false) })
		})
		if small {
			search()
		}
		if len(filtered) == 0 {
			ui.Column(c).Grow(1).Center().Background(t.Surface).Radius(radiusPanel).Children(func() { emptyState(c, needle != "", true) })
		} else {
			ui.Column(c).Grow(1).Radius(radiusPanel).Clip().Background(t.Surface).Children(func() {
				if width >= 730 {
					ui.Row(c).Height(44).Shrink(0).PaddingX(20).Gap(12).Background(t.Text.Alpha(.025)).Children(func() {
						quiet(c, "录像名称").Grow(1)
						quiet(c, "时长").Width(86)
						quiet(c, "状态").Width(134)
						quiet(c, "操作").Width(160)
					})
					rule(c)
				}
				s.libraryList.Key = func(i int) any { return filtered[i] }
				rows := ui.List(c.Key("library"), &s.libraryList, len(filtered), func(i int) { s.recordingRow(c, filtered[i], width, true) }).Grow(1).Dividers(1, t.Border.Alpha(.62))
				scrollHint(c, rows, 4)
			})
		}
		quiet(c, "仅列出本次打开的录像。退出后请重新导入。").MaxLines(2).Shrink(0)
	})
}

func (s *studio) recordingRow(c *ui.Context, r *recording, w float32, manage bool) {
	t := c.Theme()
	small := w < 730
	pad, gap := float32(20), float32(12)
	if w < 510 {
		pad, gap = 10, 6
	}
	label, color, open := "待取帧", t.TextMuted, "取帧"
	n := r.visibleCount()
	switch {
	case r.Trashed:
		label, color, open = "已移至"+trashName(), t.TextMuted, "显示 PDF"
	case r.Exported != "" && !r.Dirty:
		label, color, open = fmt.Sprintf("已导出 · %d 页", n), t.Success, "查看"
	case len(r.Pages) > 0:
		label, color, open = fmt.Sprintf("待导出 · %d 页", n), t.Accent, "整理"
	case r.Started:
		label, color = "待识别", t.Accent
	}
	ui.Row(c.Key(r)).Height(68).Shrink(0).PaddingX(pad).Gap(gap).Children(func() {
		b := ui.ButtonBase(c).Role(ui.RoleButton).Label(r.Name).Grow(1).Shrink(1).Height(58).Padding(0).Gap(gap).Radius(8)
		if b.Hovered() {
			b.Background(t.SurfaceHover)
		}
		selectVideo := func() {
			if r.Trashed {
				s.reveal(r)
			} else {
				s.open(r)
			}
		}
		b.OnClick(selectVideo).Children(func() {
			if w > 390 {
				ui.Icon(c, iVideo).TextColor(t.Accent).FontSize(21).Shrink(0)
			}
			ui.Column(c).Grow(1).Shrink(1).Gap(4).Children(func() {
				ink(c, r.Name, 14, 580, t.Text).SingleLine().Tooltip(r.Path)
				if small {
					ink(c, displayDuration(r.Duration)+"  ·  "+label, 12, 480, color).SingleLine()
				} else {
					quiet(c, fmt.Sprintf("%d × %d", r.Width, r.Height)).FontSize(12).SingleLine()
				}
			})
		})
		if !small {
			number(c, displayDuration(r.Duration), 13, t.TextMuted).Width(86)
			ui.Row(c).Width(134).Gap(8).Children(func() { dot(c, color); ink(c, label, 13, 500, color).SingleLine() })
		}
		actions := ui.Row(c).Gap(4).Shrink(0)
		if !small {
			actions.Width(160)
		}
		actions.Children(func() {
			if !small {
				ui.Spacer(c)
			}
			if w > 480 && r.Exported != "" && !r.Trashed {
				tool(c, "显示 PDF", iFolder).OnClick(func() { s.reveal(r) })
			}
			action(c, open, iNext, link).PaddingX(4).OnClick(selectVideo)
			if manage {
				tool(c, "从列表移除 "+r.Name, iClose).OnClick(func() { s.remove(r) })
			}
		})
	})
}
func (s *studio) appearanceMenu(c *ui.Context) {
	icon := iSun
	if c.Theme().Dark {
		icon = iMoon
	}
	tool(c, "外观", icon).PopoverMenuButton(func(m *ui.Menu) {
		for _, choice := range []struct {
			label string
			mode  mygo.ThemeSource
		}{{"跟随系统", mygo.ThemeSystem}, {"日间", mygo.ThemeLight}, {"夜间", mygo.ThemeDark}} {
			if m.Item(choice.label).Radio(s.appearance == choice.mode).Chosen() {
				s.setAppearance(choice.mode)
			}
		}
	}, ui.PopoverMenuButtonOptions{At: ui.AnchorBottomEnd, Self: ui.AnchorTopEnd,
		Item: func(row ui.Element) { row.Padding(8, 12).Radius(radiusControl) }})
}
