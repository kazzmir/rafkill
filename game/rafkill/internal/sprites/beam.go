package sprites

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/rafkill/game/rafkill/internal/sim"
)

func drawBeam(dst *ebiten.Image, beam sim.Bullet) {
	centerX := float32(beam.Pos.Horizontal)
	length := float32(beam.BeamLength)
	top := float32(beam.Pos.Vertical) - length/2
	halfWidth := float32(beam.Radius)
	tint := beamTint(beam.BeamPower)
	// The original Beam_WHull shades the first five pixels on both edges.
	for inset := float32(0); inset <= 5 && inset < halfWidth; inset++ {
		spread := halfWidth - inset
		brightness := .35 + float64(inset)*.13
		ink := color.NRGBA{uint8(float64(tint.R) * brightness), uint8(float64(tint.G) * brightness), uint8(float64(tint.B) * brightness), 225}
		vector.FillRect(dst, centerX-spread, top, spread*2, length, ink, false)
	}
	coreWidth := max(1, halfWidth*.28)
	core := color.NRGBA{tint.R/3 + 170, tint.G/3 + 170, tint.B/3 + 170, 235}
	vector.FillRect(dst, centerX-coreWidth, top, coreWidth*2, length, core, false)
	if beam.BeamPower > 0 && halfWidth > 3 {
		for row := max(0, int(top)); row < int(top+length); row += 2 {
			phase := float64(beam.BeamAngle+row*4) * math.Pi / 180
			if math.Cos(phase) <= 0 {
				offset := float32(math.Sin(phase)) * halfWidth * .82
				vector.FillCircle(dst, centerX-offset, float32(row), 1, core, true)
			}
		}
	}
}

// Beam_WHull uses a hue of 70 degrees per point of projectile strength.
func beamTint(power int) color.RGBA {
	return saturatedHue((power+1)*140%360, 255)
}

func saturatedHue(hue int, brightness uint8) color.RGBA {
	rising := uint8((hue % 60) * int(brightness) / 60)
	falling := brightness - rising
	switch hue / 60 {
	case 0:
		return color.RGBA{brightness, rising, 0, 255}
	case 1:
		return color.RGBA{falling, brightness, 0, 255}
	case 2:
		return color.RGBA{0, brightness, rising, 255}
	case 3:
		return color.RGBA{0, falling, brightness, 255}
	case 4:
		return color.RGBA{rising, 0, brightness, 255}
	default:
		return color.RGBA{brightness, 0, falling, 255}
	}
}
