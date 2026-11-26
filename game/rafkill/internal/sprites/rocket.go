package sprites

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/rafkill/game/rafkill/internal/sim"
)

func drawRocket(dst *ebiten.Image, bullet sim.Bullet) {
	left, top := float32(math.Trunc(bullet.Pos.Horizontal)), float32(math.Trunc(bullet.Pos.Vertical))
	width, length, noseOverhang := float32(4), float32(20), float32(0)
	body, tip := uint8(200), uint8(230)
	if bullet.Pattern == sim.HeavyRocket {
		width, length, noseOverhang = 6, 30, 2
		body, tip = 120, 190
	}
	vector.FillRect(dst, left, top+3, width+1, length-2, color.RGBA{body, body, body, 255}, false)
	var nose vector.Path
	nose.MoveTo(left-noseOverhang, top+3)
	nose.LineTo(left+width/2, top)
	nose.LineTo(left+width+noseOverhang, top+3)
	nose.Close()
	var opts vector.DrawPathOptions
	opts.ColorScale.ScaleWithColor(color.RGBA{tip, tip, tip, 255})
	vector.FillPath(dst, &nose, nil, &opts)
}
