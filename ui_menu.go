package main

import (
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (s *studio) beginSearch() {
	s.navigate(library)
	s.focusSearch = true
}

func (s *studio) stopWork() {
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
}

func (s *studio) shortcuts(c *ui.Context) {
	if s.modal != nil {
		return
	}
	once := func(mods ui.Modifiers, key ui.Key) bool { return c.Shortcut(mods, key) && !c.ShortcutRepeated() }
	if s.busy != "" {
		return
	}
	switch {
	case once(0, ui.KeyF11):
		if s.win != nil {
			s.win.ToggleFullScreen()
		}
	case once(ui.Cmd, ui.Key1):
		s.navigate(desk)
	case once(ui.Cmd, ui.Key2):
		s.navigate(library)
	case once(ui.Cmd, ui.KeyO):
		s.choose(false)
	case once(ui.Cmd|ui.Shift, ui.KeyO):
		s.choose(true)
	case once(ui.Cmd, ui.KeyF):
		s.beginSearch()
	case once(ui.Cmd, ui.KeyE):
		s.exportDialog()
	case once(ui.Cmd, ui.KeyComma):
		s.scanOptions()
	case once(ui.Cmd, ui.KeySlash) || once(0, ui.KeyF1):
		s.help()
	case c.FocusTakesText():
		if once(0, ui.KeyEscape) {
			if s.current == library {
				s.search = ""
			} else if s.active != nil {
				s.timeText = s.timeBefore
				s.focusCanvas = true
			}
		}
	case s.current != editor || s.active == nil:
		if s.current == library && once(0, ui.KeyEscape) {
			s.navigate(desk)
		}
	case once(0, ui.KeyEscape) || once(ui.Cmd, ui.KeyBracketLeft):
		switch {
		case s.focus:
			s.toggleFocus()
		case s.active.Mode != review:
			s.cancelCrop()
		default:
			s.navigate(library)
		}
	case s.active.Trashed:
	case once(ui.Cmd, ui.KeyEnter):
		s.scan()
	case once(0, ui.KeyF):
		s.toggleFocus()
	case once(0, ui.KeyH):
		if s.lens.zoom > 1 && s.active.Mode != review {
			s.lens.hand = !s.lens.hand
		}
	case c.Shortcut(ui.Cmd, ui.KeyEqual) || c.Shortcut(ui.Cmd|ui.Shift, ui.KeyEqual):
		s.lens.zoomBy(1.25)
	case c.Shortcut(ui.Cmd, ui.KeyMinus):
		s.lens.zoomBy(.8)
	case once(ui.Cmd, ui.Key0):
		s.lens.reset()
	case c.Shortcut(0, ui.KeyLeft):
		s.seek(s.active.At - .5)
	case c.Shortcut(0, ui.KeyRight):
		s.seek(s.active.At + .5)
	case !s.editable():
	case c.Shortcut(0, ui.KeyUp):
		s.selectRelative(-1, false)
	case c.Shortcut(0, ui.KeyDown):
		s.selectRelative(1, false)
	case c.Shortcut(ui.Alt, ui.KeyUp):
		s.selectRelative(-1, true)
	case c.Shortcut(ui.Alt, ui.KeyDown):
		s.selectRelative(1, true)
	case once(ui.Cmd, ui.KeyZ):
		s.undo(false)
	case once(ui.Cmd|ui.Shift, ui.KeyZ) || once(ui.Cmd, ui.KeyY):
		s.undo(true)
	case once(0, ui.KeyDelete) || once(0, ui.KeyBackspace):
		if !s.active.Hidden && s.active.Selected >= 0 {
			s.active.togglePage(s.active.Selected)
			s.syncSelection()
		}
	case once(0, ui.KeyA):
		s.saveFrame(false)
	case once(0, ui.KeyR):
		s.saveFrame(true)
	}
}

func (s *studio) installMenu() {
	if runtime.GOOS != "darwin" {
		return
	}
	item := func(label, key string, run func()) *mygo.MenuItem {
		return &mygo.MenuItem{Label: label, Accelerator: "CmdOrCtrl+" + key,
			Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				s.win.Update(func() {
					if s.modal == nil && s.busy == "" && s.ctx.Err() == nil {
						run()
					}
				})
			}}
	}
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu, Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleAbout}, mygo.Separator(),
			item("识别设置…", ",", s.scanOptions), mygo.Separator(),
			{Role: mygo.RoleServices}, mygo.Separator(),
			{Role: mygo.RoleHide}, {Role: mygo.RoleHideOthers}, {Role: mygo.RoleUnhide}, mygo.Separator(),
			{Role: mygo.RoleQuit},
		}},
		{Label: "文件", Submenu: []*mygo.MenuItem{
			item("导入录像…", "O", func() { s.choose(false) }),
			item("导入文件夹…", "Shift+O", func() { s.choose(true) }), mygo.Separator(),
			item("识别翻页", "Enter", s.scan),
			item("导出 PDF…", "E", s.exportDialog), mygo.Separator(), {Role: mygo.RoleClose},
		}},
		{Role: mygo.RoleEditMenu, Label: "编辑"},
		{Label: "显示", Submenu: []*mygo.MenuItem{
			item("取帧台", "1", func() { s.navigate(desk) }),
			item("录像列表", "2", func() { s.navigate(library) }),
			item("搜索录像", "F", s.beginSearch), mygo.Separator(),
			{Role: mygo.RoleToggleFullScreen},
		}},
		{Role: mygo.RoleWindowMenu, Label: "窗口"},
		{Label: "帮助", Submenu: []*mygo.MenuItem{item("快捷键", "/", s.help)}},
	}))
}
