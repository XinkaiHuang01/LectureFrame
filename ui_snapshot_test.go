package main

import (
	"context"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func testWindow(s *studio, w, h int) *ui.Tester {
	return ui.NewTesterWith(s.view, w, h, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
}

func testStudio() *studio {
	s := newStudio(context.Background(), locateMedia())
	names := []string{"第 01 讲  角度与弧度.mp4", "第 02 讲  单位圆与三角函数.mov", "第 03 讲  诱导公式.mkv", "第 04 讲  正弦函数的图像与性质.mp4"}
	for i, name := range names {
		r := newRecording(video{Name: name, Path: name, Width: 1920, Height: 1080, Duration: 2165 + float64(137*i)}, options{Sensitivity: 1})
		s.videos = append(s.videos, r)
	}
	r := s.videos[3]
	r.Started = true
	for i, t := range []float64{12, 132.125, 317.45, 488, 597, 821, 975, 1145.375, 1312, 1510, 1721, 1921, 2122.5, 2400} {
		r.Pages = append(r.Pages, framePage{Seconds: t, First: t, Hidden: i == 3 || i == 8 || i == 12})
	}
	r.Pages[5].Crop = cropBox{.02, .02, .96, .96}
	r.choose(2)
	s.videos[0].Started = true
	s.videos[1].Pages = append([]framePage(nil), r.Pages[:5]...)
	s.videos[1].Exported = "单位圆.pdf"
	s.open(r)
	s.preview.key = fullFrame(r)
	s.preview.image = ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 64, 36)))
	return s
}

// The sample slides and all filenames here are synthetic. Only the tests and
// documentation use them. No sample recordings are inserted into the app.
func exampleSlide(i int) *image.RGBA {
	title := []string{"从单位圆到正弦曲线", "描点与连线", "正弦函数的图像与性质", "正弦曲线", "周期与频率", "改变振幅", "平移与相位", "图像变换", "图像变换", "五点作图法", "比较两个周期", "求函数的最值", "课堂练习", "回顾与思考"}[i]
	navy, blue, orange, muted := ui.Hex("#112e52"), ui.Hex("#1e63af"), ui.Hex("#e3672a"), ui.Hex("#475e78")
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Background(ui.Hex("#fffefb")).Children(func() {
			label := func(x, y, size float32, weight int, s string, color ui.Color) {
				ink(c, s, size, weight, color).SingleLine().Absolute().Top(y).Left(x)
			}
			label(104, 74, 26, 680, "数学  /  三角函数                         04", blue)
			label(104, 137, 63, 700, title, navy)
			label(104, 249, 34, 480, "在一个周期内，观察函数值随自变量的变化。", muted)
			ui.Box(c).Absolute().Left(104).Top(344).Size(1712, 420).Radius(24).Background(ui.Hex("#f3f7fa")).Draw(func(p *ui.Painter, r ui.Rect) {
				x, y := r.X+104, r.Y+198
				width := r.W - 208
				color := ui.Hex("#d9e2eb")
				for n := range 17 {
					a := x + float32(n)*width/16
					p.Line(a, y-150, a, y+150, 2, color)
				}
				for n := range 5 {
					a := y - 124 + float32(n)*62
					p.Line(x, a, x+width, a, 2, color)
				}
				p.Line(x-26, y, x+width+40, y, 2.5, muted)
				p.Line(x, y-160, x, y+162, 2.5, muted)
				f := func(n int) (float32, float32) {
					cycles := []float64{.5, 1, 1, 1, 2, 1, 1, 1.5}[i%8]
					amp := float64(124)
					if i == 5 {
						amp = 72
					}
					a := float64(n) / 800
					return x + float32(a)*width, y - float32(amp*math.Sin(a*cycles*(2*math.Pi)))
				}
				for n := range 800 {
					a, b := f(n)
					u, v := f(n + 1)
					p.Line(a, b, u, v, 7, blue)
				}
				for n, caption := range []string{"0", "π/2", "π", "3π/2", "2π"} {
					a, b := f(n * 200)
					p.Fill(ui.Rect{X: a - 11, Y: b - 11, W: 22, H: 22}, orange, 11)
					p.Text(a-12, y+164, caption, 25, muted)
				}
				p.Text(x-50, y-137, "1", 25, muted)
				p.Text(x-55, y+110, "−1", 25, muted)
			})
			for n, pair := range [][2]string{{"解析式", "y = sin x"}, {"值域", "[−1, 1]"}, {"最小正周期", "2π"}, {"对称中心", "(kπ, 0)，k ∈ ℤ"}} {
				x := float32(120 + n*428)
				label(x, 815, 25, 500, pair[0], muted)
				label(x, 861, 37, 650, pair[1], navy)
			}
			ui.Box(c).Absolute().Top(963).Left(104).Size(1712, 2).Background(ui.Hex("#e4e7e9"))
			label(104, 991, 22, 520, "例 1    取 x = 0，π/2，π，3π/2，2π，依次标出五个关键点，再用平滑曲线连接。", muted)
			label(1700, 991, 22, 630, fmt.Sprintf("%02d  /  14", i+1), blue)
		})
	}, 1920, 1080)
	return tt.Image()
}

func TestStudioArtwork(t *testing.T) {
	var dayW, dayH int
	for _, load := range []func() *ui.Bitmap{dayPrint, nightPrint} {
		if load() == nil || load() != load() {
			t.Fatal("missing or uncached artwork")
		}
		w, h := load().Size()
		if w < 1024 || h < 600 || 2*w != 3*h {
			t.Fatalf("artwork dimensions %dx%d", w, h)
		}
		if dayW != 0 && (w != dayW || h != dayH) {
			t.Fatal("the two print variants must align when switching themes")
		}
		dayW, dayH = w, h
	}
}

func TestStudioScreens(t *testing.T) {
	root := os.Getenv("LECTUREFRAME_SNAPSHOTS")
	if root == "" {
		return
	}
	if err := os.MkdirAll(root, 0755); err != nil {
		t.Fatal(err)
	}
	write := func(name string, img image.Image) {
		f, err := os.Create(filepath.Join(root, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}
	s := testStudio()
	r := s.active
	images := make(map[frameKey]*ui.Bitmap)
	for i, page := range r.Pages {
		img := exampleSlide(i)
		if i == r.Selected {
			s.preview.image = ui.NewBitmap(img)
			write("source", img)
		}
		small := image.NewRGBA(image.Rect(0, 0, 256, 144))
		for y := range 144 {
			for x := range 256 {
				small.SetRGBA(x, y, img.RGBAAt(x*1920/256, y*1080/144))
			}
		}
		box, _ := r.cropFor(i).pixels(r.video)
		images[frameKey{r.Path, page.Seconds, box}] = ui.NewBitmap(small)
	}
	s.thumbs.images = images
	for _, size := range [][2]int{{1440, 900}, {1180, 810}, {834, 1194}, {390, 844}, {320, 520}, {760, 620}, {1024, 690}} {
		w, h := size[0], size[1]
		save := func(name string, st *studio) {
			tt := testWindow(st, w, h)
			if name == "magnifier" {
				tt.Move(st.lens.width*.32+16, st.lens.height*.84+58)
				tt.KeyDown(ui.KeyM)
			}
			tt.Advance(250 * time.Millisecond)
			write(fmt.Sprintf("%s-%d", name, w), tt.Image())
		}
		home := newStudio(context.Background(), mediaTools{})
		save("desk", home)
		home.appearance = mygo.ThemeDark
		save("night", home)
		s.current = library
		save("library", s)
		s.current = editor
		s.lens.reset()
		save("editor", s)
		if w >= 1000 {
			save("magnifier", s)
		}
		s.toggleFocus()
		save("focus", s)
		s.lens.zoomAt(2.2, s.lens.width*.34, s.lens.height*.77)
		save("detail", s)
		s.toggleFocus()
		s.lens.reset()
		s.enterCrop(cropAll)
		r.Draft = cropBox{.038, .045, .924, .87}
		save("crop", s)
		s.cancelCrop()
		s.exportDialog()
		save("export", s)
		s.modal = nil
		s.scanOptions()
		s.modal.config.Hint = 1
		save("settings", s)
		s.modal = nil
	}
}
