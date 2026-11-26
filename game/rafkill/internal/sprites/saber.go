package sprites

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/rafkill/game/rafkill/internal/sim"
)

func drawSaber(dst *ebiten.Image, beam sim.Bullet) {
	centerX := float32(beam.Pos.Horizontal)
	length := float32(beam.BeamLength)
	top := float32(beam.Pos.Vertical) - length/2
	halfWidth := float32(beam.Radius)
	for inset := float32(0); inset <= 5 && inset < halfWidth; inset++ {
		tone := uint8(210 + inset*40/6)
		spread := halfWidth - inset
		vector.FillRect(dst, centerX-spread, top, spread*2, length, color.NRGBA{tone, tone, 0, 210}, false)
	}
	vector.FillRect(dst, centerX, top, 1, length, color.RGBA{250, 250, 0, 255}, false)
}

// DrawSaberCharge draws the gathering glow above the ship without changing
// simulation state or using the gameplay random number generator.
func DrawSaberCharge(dst *ebiten.Image, player sim.Point, charge, tick int) {
	if charge == 0 {
		return
	}
	centerX, centerY := float32(player.Horizontal), float32(player.Vertical-25)
	for band := 14; band > 0; band-- {
		radius := float32(band*charge) / 100
		tone := uint8(250 - band*min(170, max(0, 170-charge))/15)
		vector.FillCircle(dst, centerX, centerY, radius, color.RGBA{tone, tone, 0, 255}, true)
	}
	for spark := 0; spark < 12; spark++ {
		steps := (tick + spark*7) % 24
		distance := max(0, float64(charge)/3+float64(spark%9)-float64(steps)*1.8)
		angle := float64((spark*137+tick/24*23)%360) * math.Pi / 180
		tone := uint8(max(0, 250-int(distance*3)))
		radius := float32(min(4, 20/(distance+1)+1))
		vector.FillCircle(dst, centerX+float32(math.Cos(angle)*distance), centerY-float32(math.Sin(angle)*distance), radius, color.RGBA{tone, tone, 0, 255}, true)
	}
}
