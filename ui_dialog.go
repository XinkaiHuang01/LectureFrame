package main

import (
	"fmt"
	"runtime"

	"github.com/egoist/mygo/ui"
)

type dialog struct {
	title, detail, button  string
	open, trash, shortcuts bool
	config                 *options
	accept                 func()
}

func (s *studio) confirm(title, detail, button string, accept func()) {
	s.modal = &dialog{title: title, detail: detail, button: button, accept: accept, open: true}
}

func (s *studio) help() {
	s.modal = &dialog{title: "快捷键", button: "知道了", open: true, shortcuts: true}
}

func (s *studio) scanOptions() {
	r := s.active
	if s.current != editor || r == nil || r.Trashed || r.Mode == cropOne || r.Mode == cropNumber || s.busy != "" {
		return
	}
	draft := r.options
	d := &dialog{title: "识别设置", button: "应用设置", open: true, config: &draft}
	d.accept = func() {
		r.PreviousHint = r.Hint
		r.options = draft
		if r.Hint != 0 && r.Areas[r.Hint].W == 0 && r.Mode == review {
			s.enterCrop(cropNumber)
		}
	}
	s.modal = d
}

func (s *studio) exportDialog() {
	if !s.editable() {
		return
	}
	r := s.active
	if _, err := r.exportPages(); err != nil {
		s.failed(err)
		return
	}
	n := r.visibleCount()
	detail := fmt.Sprintf("按当前顺序保存 %d 页，每页附带录像时间书签。", n)
	if hidden := len(r.Pages) - n; hidden > 0 {
		detail += fmt.Sprintf("已隐藏的 %d 张画面不会导出。", hidden)
	}
	d := &dialog{title: "导出 PDF", detail: detail, button: "选择保存位置", open: true}
	d.accept = func() { s.exportPDF(d.trash) }
	s.modal = d
}

func (s *studio) dialogView(c *ui.Context) {
	d := s.modal
	if d == nil {
		return
	}
	var run func()
	ui.DialogBase(c.Key(d.title), &d.open, func(back, panel ui.Element) {
		modalStyle(c, back, panel, 454)
		panel.Label(d.title)
		heading(c, d.title).Shrink(0)
		scrollHint(c, ui.Scroll(c.Key("dialog-body")), 0).Shrink(1).Gap(12).Padding(2, 4, 2, 2).Children(func() {
			if d.detail != "" {
				quiet(c, d.detail).FontSize(14).LineHeight(1.6)
			}
			switch {
			case d.config != nil:
				o := d.config
				sectionTitle(c, "翻页灵敏度")
				choices(c, &o.Sensitivity, "较低", "标准", "较高").Label("翻页灵敏度")
				quiet(c, []string{"减少书写和动画产生的重复页。", "适合大部分课件录像。", "保留更多细微变化，可能产生重复页。"}[o.Sensitivity]).MaxLines(2)
				sectionTitle(c, "页码辅助")
				choices(c, &o.Hint, "关闭", "状态栏", "独立数字").Label("页码辅助")
				quiet(c, []string{"通过课件画面的变化识别翻页。", "框选显示当前页和总页数的状态栏。", "框选单独显示的页码，尽量避开其他文字。"}[o.Hint]).LineHeight(1.45)
				if o.Hint != 0 {
					label := "框选页码区"
					if s.active.Areas[o.Hint].W > 0 {
						label = "重新框选页码区"
					}
					if s.active.Mode == cropAll {
						label = "应用裁切并框选页码区"
					}
					if action(c, label, iCrop, soft).Clicked() {
						d.open = false
						run = func() {
							r := s.active
							if r.Mode == cropAll && !s.applyCrop(false) {
								return
							}
							r.PreviousHint = r.Hint
							r.options = *o
							s.enterCrop(cropNumber)
						}
					}
				}
			case d.shortcuts:
				shortcutRows(c)
			case d.title == "导出 PDF":
				rule(c)
				label := "保存成功后将原录像移至" + trashName()
				ui.Checkbox(c.Key("trash"), &d.trash, label).Label(label).Shrink(0)
				if d.trash {
					ink(c, "移动后须从"+trashName()+"恢复原录像才能继续取帧。", 13, 500, c.Theme().Danger).LineHeight(1.45)
				}
			}
		})
		ui.Row(c).Justify(ui.End).Gap(8).Shrink(0).Children(func() {
			if !d.shortcuts && action(c, "取消", nil, outlined).AutoFocus().Clicked() {
				d.open = false
			}
			if action(c, d.button, nil, filled).Clicked() {
				d.open = false
				run = d.accept
			}
		})
	})
	if !d.open {
		s.modal = nil
		if run != nil {
			run()
		}
	}
}

func shortcutRows(c *ui.Context) {
	alt := "Alt"
	if runtime.GOOS == "darwin" {
		alt = "⌥"
	}
	t := c.Theme()
	for _, e := range [][2]string{
		{"选择录像 / 文件夹", shortcut("O") + " / " + shortcut("⇧O")},
		{"取帧台 / 录像列表", shortcut("1") + " / " + shortcut("2")},
		{"搜索录像", shortcut("F")},
		{"识别翻页 / 导出 PDF", shortcut("↵") + " / " + shortcut("E")},
		{"前后移动半秒", "←  →"}, {"选择上一页 / 下一页", "↑  ↓"}, {"上移 / 下移选中页", alt + " ↑  ↓"},
		{"添加画面 / 替换选中页", "A  /  R"}, {"隐藏选中页", "Delete"},
		{"撤销 / 重做", shortcut("Z") + " / " + shortcut("⇧Z")},
		{"放大 / 缩小", shortcut("+") + " / " + shortcut("−")}, {"适合窗口", shortcut("0")},
		{"切换专注预览", "F"}, {"临时放大局部", "按住 M"}, {"切换全屏", "F11"}, {"框选时切换平移", "H"}, {"取消或返回", "Esc"},
	} {
		ui.Row(c).Gap(4).Shrink(0).Children(func() {
			ink(c, e[0], 13, 500, t.Text).Shrink(1)
			ui.Spacer(c)
			number(c, e[1], 12, t.TextMuted).Padding(4, 6).Radius(5).Background(t.Text.Alpha(.055))
		})
	}
	quiet(c, "双击放大或还原。滚轮和双指捏合可围绕指针缩放，放大后拖动画面查看细节。").LineHeight(1.5)
}

func modalStyle(c *ui.Context, back, panel ui.Element, width float32) {
	t := c.Theme()
	w, _ := c.Size()
	pad, gap := float32(24), float32(16)
	if w < 520 {
		pad, gap = 16, 12
	}
	back.Background(ui.RGBA(4, 14, 33, .33))
	panel.Width(min(width, w-24)).MaxHeightPercent(96).Padding(pad).Gap(gap).Radius(radiusDialog).
		Background(t.Surface).Shadow(0, 8, 32, 0, ui.RGBA(0, 9, 25, .14))
}
