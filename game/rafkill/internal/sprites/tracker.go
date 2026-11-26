package sprites

import (
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/rafkill/game/rafkill/internal/sim"
)

// Follow_WHull draws a white orb surrounded by twelve jittering gray spokes.
func drawTracker(dst *ebiten.Image, bullet sim.Bullet) {
	centerX, centerY := math.Trunc(bullet.Pos.Horizontal), math.Trunc(bullet.Pos.Vertical)
	rng := rand.New(rand.NewPCG(uint64(bullet.Age), uint64(int64(centerX*31+centerY))))
	for range 12 {
		tipX, tipY := centerX, centerY
		angle := rng.IntN(360)
		for step := 0; step < 7; step++ {
			previousX, previousY := tipX, tipY
			radians := float64(angle) * math.Pi / 180
			tipX += math.Cos(radians) * 2
			tipY -= math.Sin(radians) * 2
			angle = (angle + (rng.IntN(17)-8)*4 + 360) % 360
			tone := uint8(150 + step*5)
			vector.StrokeLine(dst, float32(math.Trunc(previousX)), float32(math.Trunc(previousY)), float32(math.Trunc(tipX)), float32(math.Trunc(tipY)), 1, color.RGBA{tone, tone, tone, 255}, false)
		}
	}
	vector.FillCircle(dst, float32(centerX), float32(centerY), 3, color.White, false)
}
