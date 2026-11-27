package main

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/rafkill/game/rafkill/internal/sim"
)

var (
	hudOrange   = color.RGBA{255, 128, 0, 255}
	levelColors = [3][3]int{{255, 0, 120}, {150, 220, 20}, {20, 160, 255}}
)

func (session *game) drawClassicHUD(dst *ebiten.Image, flight *sim.Flight) {
	ship := flight.Ship
	if ship.Life < 30 {
		pulse := flight.Ticks % 40
		if pulse >= 20 {
			pulse = 40 - pulse
		}
		warning := color.RGBA{uint8(85 + pulse*170/20), 0, 0, 255}
		rect(dst, 0, 0, sim.Width, 11, warning)
		rect(dst, 0, sim.Height-10, sim.Width, 10, warning)
	}
	const lcdHeight = 26
	font := session.art.hudFont
	font.draw(dst, fmt.Sprintf("Score %d", ship.Credits), 11, sim.Height-lcdHeight-2, 1, hudOrange)
	if flight.Ticks < 120 {
		for index, glyph := range fmt.Sprintf("level %d", ship.Stage) {
			y, ink := levelLetter(flight.Ticks, index)
			font.draw(dst, string(glyph), float64(300+index*10), float64(y), 1, ink)
		}
	}
	if ship.PowerBonusGoal > 0 {
		const gaugeSteps = 100
		progress := int(ship.PowerBonus / ship.PowerBonusGoal * gaugeSteps)
		drawAttributeFade(dst, sim.Width-20, progress, gaugeSteps, [3]int{50, 80, 100}, [3]int{90, 160, 200})
	}
	drawAttribute(dst, sim.Width-10, ship.Life, ship.MaxLife(), [3]int{255, 0, 0})
	drawAttribute(dst, 1, ship.Shield, ship.MaxShield(), [3]int{0, 100, 140})
}

func levelLetter(tick, index int) (int, color.RGBA) {
	phase := tick + 1
	angle := float64((phase+index*2)*12%360) * math.Pi / 180
	shade := (phase + index) % 30
	band := shade / 10
	ink := mixCreditColor(levelColors[band], levelColors[(band+1)%len(levelColors)], shade%10, 10)
	return int(200 - 8*math.Sin(angle)), ink
}

// Drawer::showAttribute used one two-pixel stripe per point of health or
// shield, leaving visible gaps at lower hull ranks rather than a solid fill.
func drawAttribute(dst *ebiten.Image, left, amount, capacity int, base [3]int) {
	drawAttributeFade(dst, left, amount, capacity, base, [3]int{255, 255, 255})
}

func drawAttributeFade(dst *ebiten.Image, left, amount, capacity int, base, tip [3]int) {
	const bottom = 470
	for point := 0; point < min(amount, capacity); point++ {
		y := bottom - bottom*point/capacity
		ink := mixCreditColor(base, tip, point*100/capacity, 100)
		rect(dst, float32(left), float32(y), 10, 2, ink)
	}
}

func (session *game) drawClassicPause(dst *ebiten.Image) {
	rect(dst, 0, 0, sim.Width, sim.Height, color.NRGBA{32, 32, 32, 156})
	rect(dst, 270, 215, 100, 50, color.RGBA{200, 0, 0, 255})
	rect(dst, 271, 216, 98, 48, color.Black)
	font := session.art.hudFont
	width := 0
	for _, glyph := range "Paused" {
		width += font[glyph].Bounds().Dx()
	}
	font.draw(dst, "Paused", float64((sim.Width-width)/2), 230, 1, hudOrange)
	centered(dst, "P / ESC  RESUME     Q  ABORT SORTIE", 320, 278, 12, paper)
}
