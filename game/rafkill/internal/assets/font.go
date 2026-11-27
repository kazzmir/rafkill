package assets

import (
	"fmt"
	"image"
	"image/color"
	"io"
)

// MonoFont decodes the single-range, one-bit Allegro font used by the menus.
func MonoFont(src []byte) (map[rune]*image.RGBA, error) {
	if len(src) < 13 || be.Uint32(src) != 1 || src[4] != 1 {
		return nil, fmt.Errorf("expected a single-range monochrome font")
	}
	first, last := be.Uint32(src[5:]), be.Uint32(src[9:])
	src = src[13:]
	if last < first || last > 0x10ffff || last-first > 1024 {
		return nil, fmt.Errorf("invalid font character range")
	}
	glyphs := make(map[rune]*image.RGBA)
	for code := first; code <= last; code++ {
		if len(src) < 4 {
			return nil, io.ErrUnexpectedEOF
		}
		width, height := int(be.Uint16(src)), int(be.Uint16(src[2:]))
		src = src[4:]
		stride := (width + 7) / 8
		if width < 1 || height < 1 || width > 128 || height > 128 || len(src) < stride*height {
			return nil, fmt.Errorf("invalid glyph %q", rune(code))
		}
		glyph := image.NewRGBA(image.Rect(0, 0, width, height))
		for row := 0; row < height; row++ {
			for col := 0; col < width; col++ {
				if src[row*stride+col/8]&(128>>uint(col%8)) != 0 {
					glyph.SetRGBA(col, row, color.RGBA{255, 255, 255, 255})
				}
			}
		}
		glyphs[rune(code)] = glyph
		src = src[stride*height:]
	}
	return glyphs, nil
}
