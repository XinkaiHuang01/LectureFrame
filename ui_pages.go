package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

func (s *studio) pagePanel(c *ui.Context) {
	r, t := s.active, c.Theme()
	count := r.visibleCount()
	title, other := "课件页", fmt.Sprintf("已隐藏 %d", len(r.Pages)-count)
	if r.Hidden {
		title, other = "已隐藏", fmt.Sprintf("课件页 %d", count)
		count = len(r.Pages) - count
	}
	ui.Row(c).Height(48).PaddingX(12).Gap(6).Shrink(0).Children(func() {
		ink(c, title, 16, 625, t.Text).SingleLine().Role(ui.RoleHeading)
		number(c, fmt.Sprint(count), 13, t.TextMuted)
		ui.Spacer(c)
		action(c, other, nil, link).Height(30).Disabled(!r.Hidden && count == len(r.Pages)).OnClick(func() {
			r.toggleHidden()
			s.syncSelection()
		})
	})
	rule(c)
	items := r.shown()
	if len(items) == 0 {
		ui.Column(c).Center().Grow(1).Gap(4).Children(func() {
			quiet(c, "所有画面都已隐藏")
			action(c, "查看隐藏画面", iRetry, link).OnClick(func() { r.toggleHidden(); s.syncSelection() })
		})
		return
	}
	list := &s.pageList
	list.Selected = &s.pageIndex
	list.Key = func(i int) any { return r.Pages[items[i]].Seconds }
	list.Label = func(i int) string {
		if r.Hidden {
			return fmt.Sprintf("隐藏画面 %d", i+1)
		}
		return fmt.Sprintf("第 %d 页", i+1)
	}
	list.Reorder = nil
	if !r.Hidden {
		list.Reorder = func(rows []int, to int) {
			if !s.editable() || len(rows) != 1 {
				return
			}
			if to > rows[0] {
				to--
			}
			r.reorder(rows[0], to)
			s.syncSelection()
		}
	}
	rows := ui.List(c.Key("page-list"), list, len(items), func(i int) {
		idx := items[i]
		page := r.Pages[idx]
		row := ui.Row(c).Height(76).Padding(8, 10, 8, 6).Gap(6).Radius(radiusControl)
		if row.RowClicked() && s.editable() {
			r.choose(idx)
		}
		fg, label := t.Text, list.Label(i)
		if idx == r.Selected {
			row.Background(t.Surface.Mix(t.Accent, .105))
			fg = t.Accent
		}
		row.Children(func() {
			if !r.Hidden {
				ui.Icon(c, iGrip).FontSize(13).TextColor(t.TextMuted).Cursor(ui.CursorGrab).Tooltip("拖动调整页序")
			}
			thumb := ui.Box(c).Size(86, 54).Radius(5).Clip().Center().Background(t.Background).Border(1, t.Border.Alpha(.62))
			if idx == r.Selected {
				thumb.Border(2, t.Accent)
			}
			thumb.Children(func() {
				if b := s.thumbnail(idx); b != nil {
					ui.Image(c, b).Fill().Fit(ui.Contain)
				} else {
					ui.Icon(c, iFrame).FontSize(19).TextColor(t.TextMuted)
				}
			})
			ui.Column(c).Gap(5).Grow(1).Shrink(1).PaddingX(2).Children(func() {
				ui.Row(c).Gap(4).Children(func() {
					ink(c, label, 13, 610, fg).SingleLine().Shrink(1)
					if page.Crop.W > 0 {
						ui.Icon(c, iCrop).FontSize(13).TextColor(t.Accent).Tooltip("已单独裁切")
					}
				})
				number(c, videoTime(page.Seconds), 12, t.TextMuted)
			})
			button, icon := "隐藏第 "+fmt.Sprint(i+1)+" 页", iHide
			if r.Hidden {
				button, icon = fmt.Sprintf("恢复画面 %d", i+1), iRetry
			}
			tool(c, button, icon).OnClick(func() {
				if s.editable() {
					r.togglePage(idx)
					s.syncSelection()
				}
			})
		})
	}).Grow(1).Padding(4).Gap(2).Label(title + "列表")
	scrollHint(c, rows, 1)
	if (rows.Changed() || rows.Submitted()) && s.editable() && s.pageIndex >= 0 && s.pageIndex < len(items) {
		r.choose(items[s.pageIndex])
	}
}
