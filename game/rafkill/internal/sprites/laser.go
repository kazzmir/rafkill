package sprites

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/rafkill/game/rafkill/internal/sim"
)

// Laser_WHull draws a narrow white-centered strip. It stays vertical even
// when the projectile is aimed slightly away from straight up.
func drawLaser(dst *ebiten.Image, bullet sim.Bullet) {
	length := bullet.LaserLength()
	left := float32(math.Trunc(bullet.Pos.Horizontal)) - 4
	top := float32(math.Trunc(bullet.Pos.Vertical)) - float32(length/2)
	base := color.RGBA{0, 240, 130, 255}
	if bullet.Damage == 6 {
		base = color.RGBA{250, 120, 50, 255}
	}
	for inset := 0; inset < 4; inset++ {
		mix := func(value uint8) uint8 { return uint8((int(value)*(4-inset) + 255*inset + 2) / 4) }
		ink := color.RGBA{mix(base.R), mix(base.G), mix(base.B), 255}
		start, height := top, float32(length)
		if inset == 0 && length > 1 {
			start++
			height--
		}
		vector.FillRect(dst, left+float32(inset), start, float32(8-inset*2), height, ink, false)
	}
}
