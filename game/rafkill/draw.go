package main

import (
	"bytes"
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/rafkill/game/rafkill/internal/sim"
	"github.com/kazzmir/rafkill/lib/coroutine"
	"golang.org/x/image/font/gofont/gomono"
)

var (
	amber      = color.RGBA{255, 199, 111, 255}
	paper      = color.RGBA{224, 234, 246, 255}
	subdued    = color.RGBA{152, 170, 192, 255}
	cyan       = color.RGBA{98, 220, 249, 255}
	red        = color.RGBA{246, 95, 80, 255}
	panelColor = color.NRGBA{8, 13, 26, 231}
	edgeColor  = color.RGBA{65, 90, 117, 255}
	fontSource = makeFont()
)

func makeFont() *text.GoTextFaceSource {
	source, err := text.NewGoTextFaceSource(bytes.NewReader(gomono.TTF))
	if err != nil {
		panic(err)
	}
	return source
}

func label(dst *ebiten.Image, s string, x, y, size float64, c color.Color) {
	drawLabel(dst, s, x, y, size, c, text.AlignStart)
}
func centered(dst *ebiten.Image, s string, x, y, size float64, c color.Color) {
	drawLabel(dst, s, x, y, size, c, text.AlignCenter)
}
func drawLabel(dst *ebiten.Image, s string, x, y, size float64, c color.Color, align text.Align) {
	opts := &text.DrawOptions{}
	opts.PrimaryAlign = align
	opts.GeoM.Translate(x, y)
	opts.ColorScale.ScaleWithColor(c)
	text.Draw(dst, s, &text.GoTextFace{Source: fontSource, Size: size}, opts)
}

func rect(dst *ebiten.Image, x, y, w, h float32, c color.Color) {
	vector.FillRect(dst, x, y, w, h, c, false)
}
func panel(dst *ebiten.Image, x, y, w, h float32) {
	rect(dst, x, y, w, h, panelColor)
	rect(dst, x, y, w, 2, edgeColor)
	rect(dst, x, y+h-1, w, 1, edgeColor)
}

func menuRows(dst *ebiten.Image, x, y, w, step float32, selected int, items []string) {
	for i, s := range items {
		at := y + float32(i)*step
		c := paper
		if i == selected {
			rect(dst, x, at, w, step-2, color.RGBA{44, 54, 75, 255})
			rect(dst, x, at, 3, step-2, amber)
			c = amber
		}
		label(dst, s, float64(x+13), float64(at+3), 17, c)
	}
}

func (g *game) drawTitleBackdrop(dst *ebiten.Image) {
	dst.DrawImage(g.art.title, nil)
	rect(dst, 0, 157, sim.Width, sim.Height-157, color.NRGBA{3, 6, 16, 105})
}

func (g *game) drawTitle(dst *ebiten.Image, choice int) {
	g.drawTitleBackdrop(dst)
	panel(dst, 130, 175, 380, 240)
	label(dst, "FLIGHT CONTROL", 154, 187, 14, cyan)
	resume := "Continue"
	if g.checkpoint == nil {
		resume += "  (no checkpoint)"
	}
	menuRows(dst, 151, 211, 338, 29, choice, []string{resume, "New campaign", "Difficulty: " + difficultyNames[g.difficulty-1], "Options", "Flight manual", "Quit"})
	if g.notice != "" {
		centered(dst, g.notice, 320, 428, 13, amber)
	}
	centered(dst, "↑ / ↓  SELECT     ENTER  CONFIRM     F11  FULLSCREEN", 320, 453, 13, paper)
}

func (g *game) message(yield coroutine.YieldFunc, title string, lines []string) error {
	prev := g.draw
	g.draw = func(dst *ebiten.Image) {
		if prev != nil {
			prev(dst)
		}
		rect(dst, 0, 0, sim.Width, sim.Height, color.NRGBA{0, 0, 0, 140})
		height := float32(99 + len(lines)*25)
		y := (sim.Height - height) / 2
		panel(dst, 38, y, 564, height)
		centered(dst, title, 320, float64(y)+16, 25, amber)
		for i, s := range lines {
			centered(dst, s, 320, float64(y)+54+float64(i)*25, 15, paper)
		}
		centered(dst, "ENTER / ESC  TO CONTINUE", 320, float64(y+height)-32, 13, subdued)
	}
	defer func() { g.draw = prev }()
	for {
		if err := yield(); err != nil {
			return err
		}
		if accept() || pressed(ebiten.KeyEscape) {
			return nil
		}
	}
}

func (g *game) sprite(dst *ebiten.Image, id int, x, y, scale, rotation, alpha float64) {
	img := g.art.sprites[id]
	var opts ebiten.DrawImageOptions
	opts.GeoM.Translate(-float64(img.Bounds().Dx())/2, -float64(img.Bounds().Dy())/2)
	opts.GeoM.Scale(scale, scale)
	opts.GeoM.Rotate(rotation)
	opts.GeoM.Translate(math.Round(x), math.Round(y))
	opts.ColorScale.ScaleAlpha(float32(alpha))
	dst.DrawImage(img, &opts)
}

func (g *game) drawShop(dst *ebiten.Image, s *sim.Ship, tab, selected, tick int, status string) {
	dst.DrawImage(g.art.shop, nil)
	panel(dst, 20, 20, 600, 73)
	label(dst, "RAF KILL / HANGAR", 36, 31, 25, amber)
	label(dst, fmt.Sprintf("NEXT SORTIE: SECTOR %02d / %02d", s.Stage, sim.StageCount), 36, 64, 13, cyan)
	drawLabel(dst, fmt.Sprintf("%d CR", s.Credits), 603, 41, 22, paper, text.AlignEnd)
	for i, name := range shopTabs {
		x := float32(20 + i*86)
		c := panelColor
		ink := subdued
		if i == tab {
			c = color.NRGBA{44, 54, 75, 255}
			ink = amber
			rect(dst, x, 101, 83, 2, amber)
		}
		rect(dst, x, 103, 83, 29, c)
		centered(dst, name, float64(x)+41, 109, 14, ink)
	}
	panel(dst, 20, 145, 393, 233)
	for i, row := range shopRows(s, tab) {
		y := float32(159 + i*40)
		ink := paper
		if !row.available {
			ink = subdued
		}
		if i == selected {
			rect(dst, 32, y, 369, 37, color.RGBA{44, 54, 75, 255})
			rect(dst, 32, y, 3, 37, amber)
			if row.available {
				ink = amber
			}
		}
		label(dst, row.name, 43, float64(y)+8, 17, ink)
		drawLabel(dst, row.detail, 388, float64(y)+9, 14, ink, text.AlignEnd)
	}
	panel(dst, 425, 145, 195, 233)
	centered(dst, fmt.Sprintf("HULL / MK %d", s.Rank), 522, 159, 15, cyan)
	g.sprite(dst, hullSprite+(s.Rank-1)*9+4+(tick/18%9-4)/2, 522, 245, 1.7, 0, 1)
	bar(dst, 445, 298, 155, s.Life, s.MaxLife(), red)
	bar(dst, 445, 317, 155, s.Shield, s.MaxShield(), cyan)
	centered(dst, fmt.Sprintf("%d / %d GUN BANKS", equipped(s.Guns[:]), s.Slots()), 522, 340, 12, paper)
	panel(dst, 20, 390, 600, 69)
	label(dst, status, 34, 399, 14, amber)
	if g.notice != "" {
		drawLabel(dst, g.notice, 607, 399, 13, red, text.AlignEnd)
	}
	label(dst, "← / →  BANK   ENTER  BUY   DEL  SELL   L  LAUNCH   ESC  BACK", 34, 432, 13, paper)
}

func equipped(guns []int) int {
	n := 0
	for _, id := range guns {
		if id != 0 {
			n++
		}
	}
	return n
}

func bar(dst *ebiten.Image, x, y, w float32, value, maxValue int, fill color.Color) {
	rect(dst, x, y, w, 8, color.RGBA{35, 45, 58, 255})
	rect(dst, x, y, w*float32(value)/float32(maxValue), 8, fill)
}

func (g *game) drawFlight(dst, bg *ebiten.Image, w *sim.Flight, paused bool) {
	if g.background {
		y := int(float64(w.Ticks)*1.55) % sim.Height
		for _, at := range []int{y - sim.Height, y} {
			var opts ebiten.DrawImageOptions
			opts.GeoM.Translate(0, float64(at))
			dst.DrawImage(bg, &opts)
		}
		rect(dst, 0, 0, sim.Width, sim.Height, color.NRGBA{0, 0, 12, 55})
	} else {
		dst.Fill(color.RGBA{8, 12, 23, 255})
	}
	for i := 0; i < 50; i++ {
		x := float32((53*i*i + 97*i + 71) % sim.Width)
		y := float32((97*i + 86 + w.Ticks/(1+i%3)) % sim.Height)
		rect(dst, x, y, 1, 1, color.NRGBA{180, 216, 240, byte(55 + 17*(i%8))})
	}
	for _, e := range w.Enemies {
		id, angle := enemySprite+e.Hull, 0.0
		if e.Boss {
			id = bossSprite
		}
		if e.Meteor {
			id = meteorSprite + e.Age/4%20
			angle = float64(e.Age) * .016
		}
		alpha := 1.0
		if e.Flash > 0 {
			alpha = .55
		}
		g.sprite(dst, id, e.Pos.X, e.Pos.Y, 1, angle, alpha)
		if e.Boss {
			bar(dst, 220, 53, 200, e.HP, e.MaxHP, amber)
			centered(dst, "SECTOR GUARDIAN", 320, 62, 12, paper)
		}
	}
	for _, d := range w.Drops {
		id := coinSprite + d.Age/3%20
		switch d.Kind {
		case sim.Health:
			id = healthSprite + d.Age/3%21
		case sim.Power:
			id = powerSprite + d.Age/3%14
		case sim.WeaponUp:
			id = weaponUpSprite + d.Age/3%20
		}
		g.sprite(dst, id, d.Pos.X, d.Pos.Y, 1, 0, 1)
	}
	for _, b := range w.Bullets {
		g.drawBullet(dst, b)
	}
	if w.Ship.Life > 0 && (w.Hit/3)%2 == 0 {
		g.sprite(dst, hullSprite+(w.Ship.Rank-1)*9+4+w.Bank, w.Player.X, w.Player.Y, 1, 0, 1)
		if w.Hit > 0 && w.Ship.Shield > 0 {
			vector.StrokeCircle(dst, float32(w.Player.X), float32(w.Player.Y), 25, 2, cyan, true)
		}
	}
	for _, b := range w.Bursts {
		if b.Age >= 60 {
			continue
		}
		id := explosionSprite + b.Age/2
		scale := 1.0
		if b.Large {
			id = largeBurstSprite + min(28, b.Age/2)
			scale = 1.7
		}
		g.sprite(dst, id, b.Pos.X, b.Pos.Y, scale, 0, 1)
	}
	panel(dst, 0, 0, sim.Width, 43)
	label(dst, "HULL", 13, 5, 12, paper)
	label(dst, "SHIELD", 13, 22, 12, paper)
	bar(dst, 68, 9, 110, w.Ship.Life, w.Ship.MaxLife(), red)
	bar(dst, 68, 26, 110, w.Ship.Shield, w.Ship.MaxShield(), cyan)
	centered(dst, fmt.Sprintf("SECTOR %02d / %02d", w.Ship.Stage, sim.StageCount), 320, 7, 16, amber)
	bank := "PRIMARY"
	if id := w.Accessory(); id != 0 {
		bank = "AUX: " + sim.Weapons[id-1].Name
	}
	centered(dst, bank, 320, 25, 11, subdued)
	drawLabel(dst, fmt.Sprintf("%d CR", w.Ship.Credits), 627, 10, 17, paper, text.AlignEnd)
	if w.Ticks < 130 {
		panel(dst, 160, 191, 320, 62)
		centered(dst, fmt.Sprintf("ENTERING SECTOR %02d", w.Ship.Stage), 320, 207, 24, amber)
	}
	if paused {
		rect(dst, 0, 0, sim.Width, sim.Height, color.NRGBA{0, 0, 0, 148})
		panel(dst, 105, 179, 430, 119)
		centered(dst, "PAUSED", 320, 193, 28, amber)
		centered(dst, "P / ESC  RESUME     Q  ABORT SORTIE", 320, 253, 16, paper)
	}
}

func (g *game) drawBullet(dst *ebiten.Image, b sim.Bullet) {
	x, y, r := float32(b.Pos.X), float32(b.Pos.Y), float32(b.Radius)
	if b.Pattern == sim.Swirl {
		g.sprite(dst, twirlSprite, b.Pos.X, b.Pos.Y, 1, float64(b.Age)*.2, 1)
		return
	}
	if b.Pattern == sim.Chain {
		g.sprite(dst, chainSprite, b.Pos.X, b.Pos.Y, 1, float64(b.Age)*.2, 1)
		return
	}
	if !b.Friendly {
		vector.FillCircle(dst, x, y, r, color.RGBA{244, 92, 44, 255}, true)
		vector.FillCircle(dst, x, y, r*.48, amber, true)
		return
	}
	switch b.Pattern {
	case sim.Pulse, sim.Saber:
		vector.StrokeCircle(dst, x, y, r, 2, cyan, true)
		vector.FillCircle(dst, x, y, r*.37, paper, true)
	case sim.Seeker, sim.Missile:
		vector.StrokeLine(dst, x, y, x-float32(b.Velocity.X), y-float32(b.Velocity.Y), 6, amber, true)
		vector.FillCircle(dst, x, y, 3, paper, true)
	default:
		vector.StrokeLine(dst, x, y, x-float32(b.Velocity.X), y-float32(b.Velocity.Y), r, cyan, true)
		vector.FillCircle(dst, x, y, 1.5, paper, true)
	}
}
