package main

import (
	"fmt"
	"log"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"

	"local/lectureframe/resources"
)

// The inset of a grouped control is 4, so its buttons have radius 12 - 4.
const (
	radiusTag     = 6
	radiusControl = 8
	radiusGroup   = 12
	radiusPanel   = 16
	radiusDialog  = 20
	actionIcon    = 16
)

func deskMargin(width float32) float32 {
	switch {
	case width < 480:
		return 12
	case width < 760:
		return 16
	case width < 1024:
		return 24
	case width < 1280:
		return 32
	default:
		return 48
	}
}

func deskWidth(w float32) float32 {
	return min(1392, w-2*deskMargin(w))
}

func scrollHint(c *ui.Context, container ui.Element, side float32) ui.Element {
	return container.KeepScrollbars(true).
		ScrollbarStyle(ui.ScrollbarStyle{ThumbWidth: 4, Thumb: c.Theme().TextMuted.Alpha(.42)}).
		ScrollbarInsets(4, side, 4, side)
}

// Portrait windows have room below the content, not beside it.
func stackPanels(w, h float32) bool {
	return w < 760 || (w < 1024 && h > w*1.15)
}

func loadPrint(name string) func() *ui.Bitmap {
	return sync.OnceValue(func() *ui.Bitmap {
		data, err := resources.ReadArtwork(name)
		var art *ui.Bitmap
		if err == nil {
			art, err = ui.DecodeBitmap(data)
		}
		if err != nil {
			log.Printf("无法载入插画 %s：%v", name, err)
			return nil
		}
		return art
	})
}

var dayPrint = loadPrint("dawn.png")
var nightPrint = loadPrint("nocturne.png")

func filmPrint(c *ui.Context, x, y float32) {
	print := dayPrint
	if c.Theme().Dark {
		print = nightPrint
	}
	if art := print(); art != nil {
		ui.Image(c, art).Absolute().Fill().Fit(ui.Cover).ObjectPosition(x, y).
			AccessHidden(true).IgnoreInput(true)
	}
}

func inkTheme(dark bool, prefs ui.Preferences) *ui.Theme {
	t := ui.LightTheme().WithAccent(ui.Hex("#174f9b"))
	t.Background = ui.Hex("#f8f8f6")
	t.Surface = ui.Hex("#ffffff")
	t.SurfaceHover = ui.Hex("#eef1f4")
	t.SurfacePressed = ui.Hex("#e0e8f4")
	t.Border = ui.Hex("#dae0e6")
	t.Text = ui.Hex("#14253c")
	t.TextMuted = ui.Hex("#58687c")
	t.Success = ui.Hex("#137862")
	t.Warning = ui.Hex("#b35417")
	t.Danger = ui.Hex("#b94336")
	if dark {
		t = ui.DarkTheme().WithAccent(ui.Hex("#8abaff"))
		t.Background = ui.Hex("#0d1421")
		t.Surface = ui.Hex("#162132")
		t.SurfaceHover = ui.Hex("#1f2e44")
		t.SurfacePressed = ui.Hex("#283e5d")
		t.Border = ui.Hex("#304056")
		t.Text = ui.Hex("#f3f6fc")
		t.TextMuted = ui.Hex("#a0b1c8")
		t.Success = ui.Hex("#71d2ba")
		t.Warning = ui.Hex("#ffb675")
		t.Danger = ui.Hex("#ff9589")
	}
	t.FontSize = 14
	t.Radius = radiusControl
	t.Focus = t.Accent.Alpha(.82)
	t.FocusRingWidth = 1.75
	t.FocusRingOffset = 2
	t.TooltipDelay = 480 * time.Millisecond
	prefs.Accent = ui.Transparent
	return t.WithPreferences(prefs)
}

func ink(c *ui.Context, value string, size float32, weight int, color ui.Color) ui.Element {
	return ui.Text(c, value).FontSize(size).FontWeight(weight).TextColor(color)
}

func quiet(c *ui.Context, value string) ui.Element {
	return ink(c, value, 13, 400, c.Theme().TextMuted)
}

func number(c *ui.Context, value string, size float32, color ui.Color) ui.Element {
	return ink(c, value, size, 500, color).FontFeatures("tnum").SingleLine()
}

func heading(c *ui.Context, title string) ui.Element {
	return ink(c, title, 19, 650, c.Theme().Text).SingleLine().Role(ui.RoleHeading)
}

func rule(c *ui.Context) {
	ui.Box(c).Height(1).Shrink(0).Background(c.Theme().Border.Alpha(.67))
}

func dot(c *ui.Context, color ui.Color) {
	ui.Box(c).Size(7, 7).Radius(4).Background(color)
}

var hoverMotion = ui.ElementTransition{Colors: true, Duration: 125 * time.Millisecond}

type buttonLook int

const (
	plain buttonLook = iota
	link
	outlined
	filled
	destructive
	soft
)

func action(c *ui.Context, label string, symbol *ui.SVG, style buttonLook) ui.Element {
	t := c.Theme()
	b := ui.ButtonBase(c).Label(label).Role(ui.RoleButton).Height(36).Radius(radiusControl).Gap(8).PaddingX(12)
	fg, bg, over := t.Text, ui.Transparent, t.SurfaceHover
	switch style {
	case filled:
		fg, bg, over = t.AccentText, t.Accent, t.AccentHover
	case soft:
		fg, bg, over = t.Accent, t.Surface.Mix(t.Accent, .085), t.Surface.Mix(t.Accent, .15)
	case outlined:
		b.Border(1, t.Border)
		bg = t.Surface
	case link:
		fg, over = t.Accent, t.Accent.Alpha(.08)
		b.PaddingX(8)
	case destructive:
		fg, over = t.Danger, t.Danger.Alpha(.08)
	case plain:
		fg = t.TextMuted
		b.PaddingX(8)
	}
	if b.Pressed() {
		bg = over.Mix(fg, .095)
	} else if b.Hovered() {
		bg = over
	}
	return b.TextColor(fg).FontSize(14).FontWeight(500).Background(bg).Transition(hoverMotion).Children(func() {
		if symbol != nil {
			ui.Icon(c, symbol).FontSize(actionIcon)
		}
		if label != "" {
			ui.Text(c, label).SingleLine()
		}
	})
}

func tool(c *ui.Context, label string, symbol *ui.SVG) ui.Element {
	return action(c, "", symbol, plain).Label(label).Tooltip(label).Size(32, 32).Padding(0)
}

// Keep the native radio group and keyboard behavior. A checkmark remains
// visible when the theme or display makes selected colors hard to distinguish.
func choices(c *ui.Context, selected *int, labels ...string) ui.Element {
	t := c.Theme()
	parts := ui.SegmentedBase(c, selected, len(labels))
	parts.Track.Padding(4).Gap(4).Radius(radiusGroup).Background(t.Text.Alpha(.06)).Children(func() {
		for i, label := range labels {
			part := parts.Segment(i).Label(label).Height(32).Gap(4).Radius(radiusControl).Center()
			color := t.TextMuted
			if i == *selected {
				part.Background(t.Surface)
				color = t.Accent
			} else if part.Hovered() {
				part.Background(t.SurfaceHover)
			}
			part.Children(func() {
				if i == *selected {
					ui.Icon(c, iCheck).FontSize(14).TextColor(color)
				}
				ink(c, label, 13, 540, color).SingleLine()
			})
		}
	})
	return parts.Track.FillEqually()
}

func textBox(e ui.Element, t *ui.Theme) ui.Element {
	outline := t.Border
	if e.Focused() || e.FocusWithin() {
		outline = t.Accent
	} else if e.Hovered() {
		outline = t.Border.Mix(t.Text, .25)
	}
	return e.Background(t.Surface).Border(1, outline).Radius(radiusControl).FontSize(14).Padding(8, 12).
		FocusRingOffset(1).FocusRingColor(t.Accent.Alpha(.2)).Transition(hoverMotion)
}

func shortcut(keys string) string {
	if runtime.GOOS == "darwin" {
		return "⌘" + keys
	}
	return "Ctrl+" + strings.ReplaceAll(keys, "⇧", "Shift+")
}

func displayDuration(seconds float64) string {
	if seconds <= 0 {
		return "—"
	}
	n := int(seconds)
	if n >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", n/3600, n/60%60, n%60)
	}
	return fmt.Sprintf("%02d:%02d", n/60, n%60)
}

func lineIcon(path string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="` + path + `"/></svg>`))
}

var (
	iLibrary = lineIcon("M4 4h4v16H4z M12 4v16m4-15 4 14")

	iMoon   = lineIcon("M20.8 13.2A9 9 0 0 1 10.7 3.1a9 9 0 1 0 10.1 10.1Z")
	iSun    = lineIcon("M17 12A5 5 0 1 1 7 12a5 5 0 1 1 10 0 M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.5 1.5m11 11L19 19M5 19l1.5-1.5m11-11L19 5")
	iFolder = lineIcon("M2.5 18V6a2 2 0 0 1 2-2h5l2 2.5h8a2 2 0 0 1 2 2V18a2 2 0 0 1-2 2h-15a2 2 0 0 1-2-2Z M3 10h18")
	iPlus   = lineIcon("M5 12h14 M12 5v14")
	iClose  = lineIcon("M6 6l12 12M6 18 18 6")
	iBack   = lineIcon("M10 5l-7 7 7 7 M4 12h17")

	iNext     = lineIcon("M9 5l7 7-7 7")
	iUp       = lineIcon("M5 15l7-7 7 7")
	iDown     = lineIcon("M5 9l7 7 7-7")
	iDownload = lineIcon("M4 15v3a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-3M12 3v12m-5-5 5 5 5-5")
	iImport   = lineIcon("M4 15v3a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-3M12 15V3m-5 5 5-5 5 5")

	iVideo = lineIcon("M2 6a2 2 0 0 1 2-2h16a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2z M10 8.5v7L16 12z")

	iSpark = lineIcon("M10 4C9 10 8 11 2 12c6 1 7 2 8 8 1-6 2-7 8-8-6-1-7-2-8-8Z M19 2v6m-3-3h6M19 17v4m-2-2h4")

	iLock  = lineIcon("M5 10h14a1 1 0 0 1 1 1v9a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1v-9a1 1 0 0 1 1-1ZM8 10V7a4 4 0 0 1 8 0v3M12 14v3")
	iCheck = lineIcon("M4 12l5 5L20 6")
	iRetry = lineIcon("M3 5v6h6M3 11a9 9 0 1 1 2 7")

	iInfo = lineIcon("M12 16v-5m0-3.5v-.1M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0")
)

// A film cell and a sheet share the same horizon and orange exposure.
var (
	brand     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 40 40"><path d="M2 14V6h9m18 0h9v8M2 26v8h9m18 0h9v-8" fill="none" stroke="currentColor" stroke-width="3.7" stroke-linecap="round" stroke-linejoin="round"/><path d="M10 21a10 10 0 0 1 20 0" fill="#ff682e"/><path d="M8 22h24M10 27h20" fill="none" stroke="currentColor" stroke-width="3.2" stroke-linecap="round"/></svg>`))
	emptyFilm = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 86 60"><g fill="none" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round"><path d="M2 21h82v30H2z" fill="#165098"/><path stroke="#ffefdb" stroke-width="2.5" stroke-dasharray="4 4" d="M4 25h78M4 47h78"/><path fill="#fff3d9" d="M2 29h14v14H2zm67 0h15v14H69z"/><g transform="rotate(-10 43 30)"><path d="M20 9H65V39L56 48H20Z" fill="#fffaf0"/><path d="M56 48v-9h9" fill="#ffcd78"/><path d="M31 30a11 11 0 0 1 22 0" fill="#ff7835" stroke="none"/><path d="M26 30h33M26 34h33M26 38h26"/></g></g></svg>`))
	iFrame    = lineIcon("M8 3H3v5m13-5h5v5M3 16v5h5m13-5v5h-5M7 8h10v8H7z")
	iCrop     = lineIcon("M6 3v13a2 2 0 0 0 2 2h13M3 6h13a2 2 0 0 1 2 2v13")
	iFit      = lineIcon("M8 4H4v4m12-4h4v4M4 16v4h4m12-4v4h-4M8 12h8M12 8v8")
	iIn       = lineIcon("M14 14l6.5 6.5M16.5 10A6.5 6.5 0 1 1 3.5 10a6.5 6.5 0 0 1 13 0M7 10h6m-3-3v6")
	iOut      = lineIcon("M14 14l6.5 6.5M16.5 10A6.5 6.5 0 1 1 3.5 10a6.5 6.5 0 0 1 13 0M7 10h6")
	iWide     = lineIcon("M9 3H3v6m0-6 6.5 6.5M15 21h6v-6m0 6-6.5-6.5M15 3h6v6m0-6-6.5 6.5M9 21H3v-6m0 6 6.5-6.5")
	iNarrow   = lineIcon("M9 3v6H3m6 0L3 3M15 3v6h6m-6 0 6-6M9 21v-6H3m6 0-6 6M15 21v-6h6m-6 0 6 6")
	iSidebar  = lineIcon("M4 4h16a1 1 0 0 1 1 1v14a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1ZM14 4v16")
	iHand     = lineIcon("M7 12V6a1.5 1.5 0 0 1 3 0v5-7a1.5 1.5 0 0 1 3 0v7-6a1.5 1.5 0 0 1 3 0v7-4a1.5 1.5 0 0 1 3 0v7c0 9-10 8-13 3l-3-5a1.8 1.8 0 0 1 3-2l1 1z")
	iPrev     = lineIcon("M15 5l-7 7 7 7")
	iScan     = lineIcon("M8 4H4v4m12-4h4v4M4 16v4h4m12-4v4h-4M2 12h20M8 8h8m-8 8h5")

	iHide     = lineIcon("M3 3l18 18M10 5.5C15 4.5 19 7 22 12l-2.5 3.3M6 7C4 8.5 3 10 2 12c3 5 9 9 15 5M10 10a3 3 0 0 0 4 4")
	iGrip     = lineIcon("M9 5v.5m0 6v.5m0 6v.5M15 5v.5m0 6v.5m0 6v.5")
	iUndo     = lineIcon("M9 4 3 10l6 6M4 10h11a6 6 0 0 1 6 6v3")
	iRedo     = lineIcon("M15 4l6 6-6 6M20 10H9a6 6 0 0 0-6 6v3")
	iSearch   = lineIcon("M16 16l5 5M18 10.5A7.5 7.5 0 1 1 3 10.5a7.5 7.5 0 0 1 15 0")
	iKeyboard = lineIcon("M3 5h18v14H3zM6 9h.5m3 0h.5m3 0h.5m3 0h.5M6 12h.5m3 0h.5m3 0h.5m3 0h.5M9 15h6")
	iAdjust   = lineIcon("M3 7h9m5 0h4M3 17h4m5 0h9M17 7a2.5 2.5 0 1 1-5 0 2.5 2.5 0 0 1 5 0M12 17a2.5 2.5 0 1 1-5 0 2.5 2.5 0 0 1 5 0")
)

func divider(c *ui.Context) { ui.Box(c).Size(1, 16).Shrink(0).Background(c.Theme().Border) }
func trashName() string {
	if runtime.GOOS == "windows" {
		return "回收站"
	}
	return "废纸篓"
}
func (s *studio) reveal(r *recording) {
	if r.Exported != "" {
		revealFile(r.Exported)
	}
}
func serif(c *ui.Context, value string, size float32, color ui.Color) ui.Element {
	name := "Songti SC"
	if runtime.GOOS == "windows" {
		name = "SimSun"
	}
	return ink(c, value, size, 720, color).Font(name).LetterSpacing(.6).SingleLine().Role(ui.RoleHeading)
}
