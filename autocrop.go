package main

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"math"
	"slices"
)

func (m mediaTools) autoCrop(ctx context.Context, v video) (cropBox, error) {
	whole := pixelBox{W: v.Width, H: v.Height}
	var picks [4][]float64
	for _, fraction := range []float64{.19, .47, .76} {
		raw, err := m.frame(ctx, v, v.Duration*fraction, whole, 640)
		if err != nil {
			return cropBox{}, err
		}
		img, err := jpeg.Decode(bytes.NewReader(raw))
		if err != nil {
			return cropBox{}, err
		}
		for side, margin := range findMargins(img) {
			picks[side] = append(picks[side], margin)
		}
	}
	var margins [4]float64
	for side, values := range picks {
		slices.Sort(values)
		middle := values[1]
		if middle < .006 {
			continue
		}
		if math.Abs(values[0]-middle) <= .014 || math.Abs(values[2]-middle) <= .014 {
			margins[side] = middle
		}
	}
	left, top, right, bottom := margins[0], margins[1], margins[2], margins[3]
	if left+top+right+bottom == 0 {
		return cropBox{}, errors.New("没有找到稳定的边框，可在画面上手动框选。")
	}
	crop := cropBox{X: left, Y: top, W: 1 - left - right, H: 1 - top - bottom}
	if crop.W < .48 || crop.H < .48 {
		return cropBox{}, errors.New("边框位置不够明确，请手动框选。")
	}
	return crop, nil
}

type rgb struct{ r, g, b int }

func findMargins(img image.Image) [4]float64 {
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	var result [4]float64
	for side := range result {
		depth, length := width, height
		if side%2 == 1 {
			depth, length = height, width
		}
		at := func(d, along int) rgb {
			x, y := d, along
			switch side {
			case 1:
				x, y = along, d
			case 2:
				x = width - 1 - d
			case 3:
				x, y = along, height-1-d
			}
			r, g, b, _ := img.At(x+bounds.Min.X, y+bounds.Min.Y).RGBA()
			return rgb{int(r >> 8), int(g >> 8), int(b >> 8)}
		}
		var rs, gs, bs []int
		for i := 1; i < 15; i++ {
			c := at(0, length*i/15)
			rs, gs, bs = append(rs, c.r), append(gs, c.g), append(bs, c.b)
		}
		slices.Sort(rs)
		slices.Sort(gs)
		slices.Sort(bs)
		matte := rgb{rs[7], gs[7], bs[7]}
		similar := func(c rgb) bool {
			r, g, b := c.r-matte.r, c.g-matte.g, c.b-matte.b
			return r*r+g*g+b*b <= 32*32
		}
		const samples = 47
		fractionMatched := func(d int) float64 {
			count := 0
			for i := 1; i <= samples; i++ {
				if similar(at(d, length*i/(samples+1))) {
					count++
				}
			}
			return float64(count) / samples
		}
		if fractionMatched(0) < .87 || fractionMatched(1) < .82 {
			continue
		}
		streak := 0
		for d := 2; d < depth*32/100; d++ {
			if fractionMatched(d) < .54 {
				streak++
			} else {
				streak = 0
			}
			if streak == 4 {
				edge := d - 3
				if edge >= 3 {
					result[side] = float64(edge) / float64(depth)
				}
				break
			}
		}
	}
	return result
}
