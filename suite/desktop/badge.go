package desktop

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"strconv"
)

func badgeLabel(n int64) string {
	switch {
	case n <= 0:
		return ""
	case n > 99:
		return "99+"
	}
	return strconv.FormatInt(n, 10)
}

var badgeColor = color.RGBA{R: 0xd9, G: 0x2d, B: 0x20, A: 0xff}

// Three-by-five glyphs stay legible at the taskbar's smallest icon size.
// Each value is one row, with its three low bits read from left to right.
var badgeDigits = [...][5]uint8{
	{7, 5, 5, 5, 7},
	{2, 6, 2, 2, 7},
	{7, 1, 7, 4, 7},
	{7, 1, 7, 1, 7},
	{5, 5, 7, 1, 1},
	{7, 4, 7, 1, 7},
	{7, 4, 7, 5, 7},
	{7, 1, 2, 2, 2},
	{7, 5, 7, 5, 7},
	{7, 5, 7, 1, 7},
}

func badgeImage(label string, size int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	center := float64(size) / 2
	for y := range size {
		for x := range size {
			dx, dy := float64(x)+0.5-center, float64(y)+0.5-center
			coverage := center - math.Hypot(dx, dy)
			switch {
			case coverage >= 1:
				img.SetRGBA(x, y, badgeColor)
			case coverage > 0:
				img.SetRGBA(x, y, color.RGBA{
					R: uint8(float64(badgeColor.R) * coverage),
					G: uint8(float64(badgeColor.G) * coverage),
					B: uint8(float64(badgeColor.B) * coverage),
					A: uint8(255 * coverage),
				})
			}
		}
	}
	if label == "" {
		return img
	}
	width := 4*len(label) - 1
	scale := max(1, min(3*size/(4*width), 3*size/20))
	left, top := (size-width*scale)/2, (size-5*scale)/2
	for i, digit := range label {
		glyph := [5]uint8{0, 2, 7, 2, 0}
		if digit != '+' {
			glyph = badgeDigits[digit-'0']
		}
		for y := range 5 * scale {
			row := glyph[y/scale]
			for x := range 3 * scale {
				if row&(4>>(x/scale)) != 0 {
					img.Set(left+i*4*scale+x, top+y, color.White)
				}
			}
		}
	}
	return img
}

func badgePNG(label string, size int) ([]byte, error) {
	var out bytes.Buffer
	if err := png.Encode(&out, badgeImage(label, size)); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
