//go:build ignore

// Run with go run scripts/icons.go from the project root on macOS.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image/color"
	"image/png"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/egoist/mygo/ui"
)

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	const dir = "build/AppIcon.iconset"
	check(os.MkdirAll(dir, 0755))
	svg, err := os.ReadFile("resources/icon.svg")
	check(err)
	icon := ui.MustParseSVG(svg)
	render := func(n int, path string) {
		f, err := os.Create(path)
		check(err)
		check(png.Encode(f, icon.Image(n, n, color.Black)))
		check(f.Close())
	}
	for _, n := range []int{16, 32, 128, 256, 512} {
		name := filepath.Join(dir, fmt.Sprintf("icon_%dx%d", n, n))
		render(n, name+".png")
		render(n*2, name+"@2x.png")
	}
	render(1024, "resources/icon.png")
	cmd := exec.Command("iconutil", "-c", "icns", dir, "-o", "resources/macos/AppIcon.icns")
	cmd.Stderr = os.Stderr
	check(cmd.Run())
	windowsIcons(icon)
	installer()
}

// Windows icon directories can contain multiple full PNG streams.
func windowsIcons(icon *ui.SVG) {
	sizes := []int{16, 24, 32, 48, 64, 128, 256}
	f, err := os.Create("build/app.ico")
	check(err)
	put := func(v any) { check(binary.Write(f, binary.LittleEndian, v)) }
	put([3]uint16{0, 1, uint16(len(sizes))})
	offset := uint32(6 + 16*len(sizes))
	var images bytes.Buffer
	for _, size := range sizes {
		prev := images.Len()
		check(png.Encode(&images, icon.Image(size, size, color.Black)))
		n := uint32(images.Len() - prev)
		put([4]byte{byte(size), byte(size), 0, 0})
		put([2]uint16{1, 32})
		put([2]uint32{n, offset})
		offset += n
	}
	_, err = images.WriteTo(f)
	check(err)
	check(f.Close())
}

func installer() {
	art := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 600 288">
    <rect x="0" y="0" width="600" height="288" fill="#ffffff" />
    <g stroke="#174f9b" stroke-width="4" fill="none" stroke-linecap="round" stroke-linejoin="round">
        <path d="M253 122v-10h10m16 0h10v10m0 12v10h-10m-16 0h-10v-10M302 128h44m-13-13 13 13-13 13"/>
    </g>
    <path d="M260 131a11 11 0 0 1 22 0Z" fill="#f3662b"/>
    <path d="M259 135h24" fill="none" stroke="#174f9b" stroke-width="3"/>
    </svg>`))
	for i, path := range []string{"build/drag.png", "build/drag@2x.png"} {
		f, err := os.Create(path)
		check(err)
		check(png.Encode(f, art.Image(600*(i+1), 288*(i+1), color.White)))
		check(f.Close())
	}
}
