package sprites

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/rafkill/game/rafkill/internal/sim"
)

// Spread_WHull draws a red disc with three rotating blue arms.
func drawSpread(dst *ebiten.Image, bullet sim.Bullet) {
	centerX, centerY := math.Trunc(bullet.Pos.Horizontal), math.Trunc(bullet.Pos.Vertical)
	vector.FillCircle(dst, float32(centerX), float32(centerY), float32(bullet.Radius), color.RGBA{235, 20, 0, 255}, false)
	ink := color.RGBA{0, 20, 235, 255}
	for arm := 0; arm < 360; arm += 120 {
		for distance := 0; distance < 5; distance++ {
			angle := float64((bullet.Age*5+arm+distance*3)%360) * math.Pi / 180
			pixelX := math.Trunc(centerX + math.Cos(angle)*float64(distance))
			pixelY := math.Trunc(centerY - math.Sin(angle)*float64(distance))
			vector.FillRect(dst, float32(pixelX), float32(pixelY), 1, 1, ink, false)
		}
	}
}
