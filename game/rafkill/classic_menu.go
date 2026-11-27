package main

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	data "github.com/kazzmir/rafkill"
	"github.com/kazzmir/rafkill/game/rafkill/internal/assets"
)

type menuFont map[rune]*ebiten.Image

func loadBitmapFonts() (menuFont, menuFont, error) {
	contents, err := data.Files.ReadFile("data/fonts.dat")
	if err != nil {
		return nil, nil, err
	}
	objects, err := assets.Archive(contents)
	if err != nil {
		return nil, nil, err
	}
	menu, err := decodeBitmapFont(objects, 28) // SQUARE_PCX in src/fonts.h
	if err != nil {
		return nil, nil, err
	}
	hud, err := decodeBitmapFont(objects, 13) // LCD_PCX in src/fonts.h
	return menu, hud, err
}

func decodeBitmapFont(objects []assets.Object, index int) (menuFont, error) {
	if len(objects) <= index || objects[index].Kind != "FONT" {
		return nil, fmt.Errorf("font %d missing from fonts.dat", index)
	}
	glyphs, err := assets.MonoFont(objects[index].Data)
	if err != nil {
		return nil, err
	}
	font := make(menuFont, len(glyphs))
	for code, glyph := range glyphs {
		font[code] = ebiten.NewImageFromImage(glyph)
	}
	return font, nil
}

func (font menuFont) draw(dst *ebiten.Image, line string, left, top, scale float64, ink color.Color) {
	for _, code := range line {
		glyph := font[code]
		if glyph == nil {
			glyph = font['?']
		}
		var opts ebiten.DrawImageOptions
		opts.GeoM.Scale(scale, scale)
		opts.GeoM.Translate(left, top)
		opts.ColorScale.ScaleWithColor(ink)
		dst.DrawImage(glyph, &opts)
		left += float64(glyph.Bounds().Dx()) * scale
	}
}

type menuEntry struct {
	name     string
	disabled bool
}

var menuGold = color.RGBA{244, 215, 7, 255}

// classicRows draws text directly over the original artwork, with the
// two-faced gold selector and warm selected lettering from RMenu.
func (font menuFont) classicRows(dst *ebiten.Image, left, top, spacing, scale float64, selected, tick int, titleScreen bool, entries []menuEntry) {
	for index, entry := range entries {
		row := top + float64(index)*spacing
		ink := color.RGBA{190, 45, 12, 255}
		if entry.disabled {
			ink = color.RGBA{115, 92, 78, 255}
		} else if index == selected {
			ink = color.RGBA{255, 136, 0, 255}
			if titleScreen {
				ink = color.RGBA{255, 45, 15, 255}
			}
		}
		if index == selected {
			goldArrow(dst, float32(left), float32(row+16*scale), tick)
		}
		font.draw(dst, entry.name, left+51+2, row+2, scale, color.Black)
		font.draw(dst, entry.name, left+51, row, scale, ink)
	}
}

func goldArrow(dst *ebiten.Image, left, center float32, tick int) {
	phase := float64(tick%60) * math.Pi / 60
	height := float32(3 + 17*math.Sin(phase))
	tone := uint8(130 + 105*float64(tick%60)/60)
	face := func(edge float32, shade uint8) {
		var arrow vector.Path
		arrow.MoveTo(left+1, center)
		arrow.LineTo(left+4, edge)
		arrow.LineTo(left+30, center)
		arrow.Close()
		var opts vector.DrawPathOptions
		opts.ColorScale.ScaleWithColor(color.RGBA{shade, shade, 0, 255})
		vector.FillPath(dst, &arrow, nil, &opts)
		vector.StrokeLine(dst, left+4, edge, left+30, center, 1, menuGold, false)
	}
	face(center-height, tone)
	face(center+height, 255-(tone-130))
}
