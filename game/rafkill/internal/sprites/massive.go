package sprites

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/rafkill/game/rafkill/internal/sim"
)

// Massive_WHull draws a rotating, irregular ten-sided shape whose size
// increases with charge. Phase offsets keep the three orbs distinct.
func drawMassive(dst *ebiten.Image, bullet sim.Bullet) {
	size := bullet.Damage * 3 / 2
	phase := bullet.MassivePhase * 107
	spin := bullet.Age*5 + phase
	if bullet.Pattern == sim.MassiveOrbit {
		spin += int(bullet.Pos.Horizontal + bullet.Pos.Vertical)
	}
	var shape vector.Path
	for point := range 10 {
		wobble := math.Sin(float64(point*43+spin*3) * math.Pi / 180)
		radius := max(1, float64(size)*(1.1+.35*wobble))
		angle := float64(spin+point*36) * math.Pi / 180
		vertexX := float32(math.Trunc(bullet.Pos.Horizontal + math.Cos(angle)*radius))
		vertexY := float32(math.Trunc(bullet.Pos.Vertical - math.Sin(angle)*radius))
		if point == 0 {
			shape.MoveTo(vertexX, vertexY)
		} else {
			shape.LineTo(vertexX, vertexY)
		}
	}
	shape.Close()
	tint := func(offset int) uint8 { return uint8(130 + 25*(1+math.Sin(float64(spin+offset)*math.Pi/180))) }
	var opts vector.DrawPathOptions
	opts.ColorScale.ScaleWithColor(color.RGBA{tint(0), tint(120), tint(240), 255})
	vector.FillPath(dst, &shape, nil, &opts)
}
