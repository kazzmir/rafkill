package sprites

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/rafkill/game/rafkill/internal/sim"
)

func drawArc(dst *ebiten.Image, bullet sim.Bullet) {
	// Arc_WHull draws a five-pixel-wide strip with two vertical gradients.
	hue := bullet.Damage % 360 * 25 % 360
	bright := saturatedHue(hue, 255)
	middle := saturatedHue((hue+12)%360, 204)
	dark := saturatedHue((hue+30)%360, 127)
	left := float32(math.Trunc(bullet.Pos.Horizontal)) - 2
	top := float32(math.Trunc(bullet.Pos.Vertical))
	for row := 0; row < sim.ArcLength; row++ {
		first, last, step, count := bright, middle, row, 5
		if row >= 5 {
			first, last, step, count = middle, dark, row-5, sim.ArcLength-5
		}
		mix := func(start, end uint8) uint8 {
			return uint8((int(start)*(count-step) + int(end)*step + count/2) / count)
		}
		ink := color.RGBA{mix(first.R, last.R), mix(first.G, last.G), mix(first.B, last.B), 255}
		vector.FillRect(dst, left, top+float32(row), 5, 1, ink, false)
	}
}
