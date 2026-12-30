package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

func (s *studio) home(c *ui.Context, w, h float32) {
	t := c.Theme()
	width := deskWidth(w)
	stacked := stackPanels(w, h)
	top := float32(16)
	if h < 700 || w < 700 {
		top = 8
	}
	ui.Column(c.Key("home")).Width(width).AlignSelf(ui.Center).Grow(1).Children(func() {
		scrollHint(c, ui.Scroll(c.Key("home-scroll")), 0).Grow(1).Padding(top, 0, 24, 0).Children(func() {
			panel := func(e ui.Element) ui.Element {
				return e.Shrink(0).Background(t.Surface).Radius(radiusPanel).Clip().Border(1, t.Border.Alpha(.72))
			}
			if stacked {
				hero := min(430, (width-2)*.655)
				form := float32(346)
				if width > 510 {
					form = 364
				}
				panel(ui.Column(c)).Height(hero + form + 2).Children(func() {
					s.welcome(c, width-2, hero)
					s.startOptions(c, width-2, form)
				})
			} else {
				height := max(364, min(h*.545, width*.49, 500))
				left := min(width-334, width*.556)
				panel(ui.Row(c)).Height(height).AlignItems(ui.Stretch).Children(func() {
					s.welcome(c, left, height-2)
					s.startOptions(c, width-left-2, height-2)
				})
			}
			gap := float32(64)
			if h < 700 || w < 570 {
				gap = 52
			}
			ui.Row(c).Height(gap).Shrink(0).Gap(8).Children(func() {
				heading(c, "本次导入")
				if len(s.videos) > 0 {
					quiet(c, fmt.Sprintf("%d 段", len(s.videos)))
				}
				ui.Spacer(c)
				action(c, "查看全部", iLibrary, link).PaddingX(4).OnClick(func() { s.navigate(library) })
			})
			ui.Column(c).Background(t.Surface).Shrink(0).Radius(radiusPanel).Clip().Children(func() {
				if len(s.videos) == 0 {
					emptyState(c, false, false)
					return
				}
				for i := range min(4, len(s.videos)) {
					if i > 0 {
						rule(c)
					}
					s.recordingRow(c, s.videos[len(s.videos)-1-i], width, false)
				}
			})
		})
	})
}

func (s *studio) welcome(c *ui.Context, width, height float32) {
	t := c.Theme()
	fg, sub, button, caption := ui.Hex("#102e4c"), ui.Hex("#535750"), ui.Hex("#10355f"), ui.Hex("#ffffff")
	if t.Dark {
		fg, sub, button, caption = ui.Hex("#fff3db"), ui.Hex("#c0cbe1"), ui.Hex("#ffdda1"), ui.Hex("#112746")
	}
	pad := min(48, max(14, width*.065))
	// Both prints are 3:2. After Cover crops a tall panel, the nearest
	// framing mark starts at 55.5% of the scaled print, not of the panel.
	const anchorX = .68
	printW := max(width, height*1.5)
	room := printW*.555 - (printW-width)*anchorX - pad
	size := min(44, max(22, width*.069))
	offset, gap := height*.12, float32(8)
	note := "将课程录像或文件夹拖到这里"
	if room < 230 {
		note = "拖入录像或文件夹"
		gap = 4
		offset = height * .095
	}
	if width < 365 {
		offset = height * .075
	}
	ui.Column(c.Key("print")).Size(width, height).Shrink(0).Clip().Children(func() {
		filmPrint(c, anchorX, .48)
		ui.Column(c).Absolute().Top(offset).Left(pad).Gap(gap).AlignItems(ui.Start).Children(func() {
			serif(c, "导入录像", size, fg).LetterSpacing(1.3)
			ink(c, note, min(16, max(12, width*.036)), 490, sub).SingleLine()
			ui.Row(c).Gap(8).Margin(gap, 0, 0, 0).Children(func() {
				bh, px := float32(40), float32(16)
				if room < 262 {
					bh, px = 34, 9
				}
				if room < 152 {
					px = 6
				}
				selectBtn := action(c, "选择文件", iPlus, filled).Height(bh).PaddingX(px).KeyShortcuts(ui.Cmd, ui.KeyO).
					Tooltip("选择课程录像  " + shortcut("O"))
				if selectBtn.Hovered() {
					button = button.Mix(t.Accent, .3)
				}
				selectBtn.Background(button).TextColor(caption).OnClick(func() { s.choose(false) })
				label := "选择文件夹"
				if room < 262 {
					label = "文件夹"
				}
				if room < 204 {
					label = ""
				}
				folder := action(c, label, iFolder, outlined).Height(bh).PaddingX(px).KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyO).
					Label("选择文件夹").Tooltip("导入整个文件夹  " + shortcut("⇧O")).OnClick(func() { s.choose(true) })
				if label == "" {
					folder.Size(34, 34).Padding(0)
				}
				bg := t.Surface.Alpha(.42)
				if folder.Hovered() {
					bg = t.Surface.Alpha(.85)
				}
				folder.Background(bg).Border(1, t.Text.Alpha(.2)).TextColor(fg)
			})
			if width >= 470 && height >= 320 {
				ui.Row(c).Gap(6).Margin(4, 0, 0, 0).TextColor(sub).Children(func() {
					ui.Icon(c, iLock).FontSize(13)
					ui.Text(c, "录像只在本机处理").FontSize(12).FontWeight(500)
				})
			}
		})
	})
}

func sectionTitle(c *ui.Context, title string) {
	ink(c, title, 14, 600, c.Theme().Text).SingleLine()
}

func (s *studio) startOptions(c *ui.Context, w, h float32) {
	t := c.Theme()
	o := &s.defaults
	pad, gap := float32(32), float32(16)
	if w < 455 || h < 420 {
		pad, gap = 24, 12
	}
	if w < 360 || h < 380 {
		pad, gap = 16, 10
	}
	hints := []string{"导入后检查裁切范围，再识别翻页。", "导入后框选状态栏的当前页和总页数。", "导入后单独框选画面中的页码数字。"}
	if o.Area == 1 {
		hints[0] = "保留完整画面，导入后可直接识别翻页。"
	} else if o.Area == 2 {
		hints[0] = "导入后框选课件范围，再识别翻页。"
	}
	areas := []string{"自动裁切", "全画面", "手动框选"}
	if w < 350 {
		areas = []string{"自动", "全画面", "手动"}
	}
	ui.Column(c.Key("defaults")).Size(w, h).Shrink(0).Padding(pad).Gap(gap).Justify(ui.SpaceBetween).Children(func() {
		ui.Row(c).Gap(8).Children(func() {
			heading(c, "提取设置")
			ui.Spacer(c)
			if *o != (options{Sensitivity: 1}) {
				action(c, "恢复默认", iRetry, link).Height(24).PaddingX(4).FontSize(12).OnClick(func() { *o = options{Sensitivity: 1} })
			}
		})
		ui.Column(c).Gap(8).Children(func() {
			sectionTitle(c, "课件区域")
			choices(c, &o.Area, areas...).Label("课件区域")
		})
		ui.Column(c).Gap(8).Children(func() {
			sectionTitle(c, "翻页灵敏度")
			choices(c, &o.Sensitivity, "较低", "标准", "较高").Label("翻页灵敏度")
		})
		ui.Column(c).Gap(8).Children(func() {
			sectionTitle(c, "页码辅助")
			choices(c, &o.Hint, "关闭", "状态栏", "独立数字").Label("页码辅助")
		})
		ui.Row(c).Gap(7).Children(func() {
			ui.Icon(c, iInfo).FontSize(14).TextColor(t.TextMuted).Shrink(0)
			quiet(c, hints[o.Hint]).FontSize(12).MaxLines(2).Shrink(1)
		})
	})
}

func emptyState(c *ui.Context, search, libraryPage bool) {
	t := c.Theme()
	w, _ := c.Size()
	title, hint := "还没有导入录像", "导入后，可在这里切换录像或继续整理课件。"
	if w < 480 {
		hint = "导入后，可在这里继续整理课件。"
	}
	if search {
		title, hint = "没有匹配的录像", "试试文件名中的其他文字。"
	}
	row := ui.Row(c).Height(112).Shrink(0).Center().Gap(16).PaddingX(12)
	if libraryPage {
		row.Height(148)
	}
	row.Children(func() {
		if search {
			ui.Icon(c, iSearch).FontSize(32).TextColor(t.TextMuted)
		} else {
			size := float32(75)
			if w < 410 {
				size = 56
			}
			ui.Image(c, emptyFilm).Size(size, size*.72).TextColor(t.Accent).Shrink(0)
		}
		ui.Column(c).Gap(4).Shrink(1).Children(func() {
			sectionTitle(c, title)
			quiet(c, hint).MaxLines(2)
		})
	})
}
