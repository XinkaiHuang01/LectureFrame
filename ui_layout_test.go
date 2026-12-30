package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestToolbarClearance(t *testing.T) {
	s := testStudio()
	tt := testWindow(s, 1440, 900)
	for _, bar := range []ui.TitleBar{{Height: 44, Left: 82}, {Height: 44, Right: 182}, {}} {
		tt.SetTitleBar(bar)
		for _, width := range []int{320, 365, 390, 449, 450, 480, 519, 530, 580, 625, 649, 690, 730, 759, 760, 800, 834, 839, 840, 865, 902, 924, 960, 996, 1024, 1060, 1110, 1140, 1180, 1280, 1360, 1440, 1680, 1920, 2560} {
			height := 810
			if width == 320 || width == 760 || width == 960 {
				height = 520
			}
			if width == 834 {
				height = 1194
			}
			tt.SetSize(width, height)
			check := func(name string) {
				t.Helper()
				b, ok := tt.Find(name)
				if !ok || b.W < 14 || b.H < 14 || b.X < -.5 || b.X+b.W > float32(width)+.5 || b.Y < -.5 || b.Y+b.H > float32(height)+.5 {
					t.Errorf("%d,%v %q outside window: %v, found %t", width, bar, name, b, ok)
				} else if b.Y < bar.Height && (b.X < bar.Left || b.X+b.W > float32(width)-bar.Right) {
					t.Errorf("%d,%v %q in system title bar: %v", width, bar, name, b)
				}
			}
			s.current = desk
			tt.Frame()
			for _, name := range []string{"取帧台", "录像列表", "外观", "快捷键", "选择文件", "选择文件夹"} {
				check(name)
			}
			s.current = editor
			tt.Frame()
			for _, name := range []string{"录像列表", "识别设置", "收起课件页", "重新识别", "导出 PDF", "录像预览", "添加当前画面", "裁切本页", "默认裁切", "重做", "专注预览", "录像时间", "放大", "放大镜", "适合窗口", "前进 0.5 秒", "后退 0.5 秒"} {
				check(name)
			}
			s.toggleFocus()
			tt.Frame()
			for _, name := range []string{"退出专注", "录像预览", "放大镜", "录像时间", "前进 0.5 秒", "后退 0.5 秒"} {
				check(name)
			}
			s.toggleFocus()
			s.enterCrop(cropAll)
			tt.Frame()
			for _, name := range []string{"自动裁切", "全画面", "取消", "专注预览", "平移画面", "识别设置"} {
				check(name)
			}
			s.cancelCrop()
			tt.Frame()
		}
	}
}

// Render the import panel at its actual sizes, including just before and
// after a folder label changes. Keep the controls clear of the printed
// framing marks and leave the first slide of the filmstrip unobstructed.
func TestImportPrintClearance(t *testing.T) {
	s := testStudio()
	tt := ui.NewTester(func(c *ui.Context) {
		w, h := c.Size()
		c.SetTheme(inkTheme(c.Theme().Dark, c.Preferences()))
		s.welcome(c, w, h)
	}, 620, 439)
	for _, dark := range []bool{false, true} {
		tt.SetDark(dark)
		for _, size := range [][2]int{
			{294, 193}, {311, 204}, {364, 238}, {378, 362}, {402, 362},
			{415, 272}, {417, 273}, {441, 386}, {465, 410}, {470, 308},
			{489, 320}, {490, 321}, {534, 374}, {535, 350}, {536, 351},
			{553, 486}, {580, 498}, {620, 439}, {774, 362}, {974, 430},
		} {
			tt.SetSize(size[0], size[1])
			tt.Frame()
			w, h := float32(size[0]), float32(size[1])
			scale := max(w/1536, h/1024)
			// First accent at x=852 in both originals. The top of the strip
			// stays below y=625 beneath the controls.
			left := 852*scale - (1536*scale-w)*.68
			top := 625*scale - (1024*scale-h)*.48
			for _, name := range []string{"导入录像", "选择文件", "选择文件夹", "录像只在本机处理"} {
				b, ok := tt.Find(name)
				if !ok && name == "录像只在本机处理" {
					continue
				}
				if !ok || b.X+b.W+6 > left || b.Y+b.H+6 > top {
					t.Errorf("panel %v, dark %t: %s %v extends outside clear area %.1f × %.1f", size, dark, name, b, left, top)
				}
			}
		}
	}
}
