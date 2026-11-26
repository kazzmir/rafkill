package sprites

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/rafkill/game/rafkill/internal/sim"
)

func drawPulse(dst *ebiten.Image, bullet sim.Bullet) {
	centerX, centerY := float32(math.Trunc(bullet.Pos.Horizontal)), float32(math.Trunc(bullet.Pos.Vertical))
	switch bullet.Pattern {
	case sim.SmallPulse:
		drawPulseTail(dst, centerX-2, centerX+2, centerY+2, centerY+7, color.RGBA{90, 245, 140, 255})
		vector.FillCircle(dst, centerX, centerY, 2, color.RGBA{0, 200, 250, 255}, false)
	case sim.LargePulse:
		// The original flame flickers; vary it by age without touching gameplay RNG.
		for flame := 0; flame < 2; flame++ {
			seed := int(centerX) + bullet.Age*17 + flame*23
			left := centerX + float32((seed%7+7)%7-3)
			right := centerX + float32(((seed/3+4)%7+7)%7-3)
			tail := centerY + float32(10+(seed&7))
			drawPulseTail(dst, left, right, centerY, tail, color.RGBA{240, 20, 0, 255})
		}
		drawPulseOval(dst, centerX, centerY-1, color.RGBA{255, 0, 0, 255})
		drawPulseOval(dst, centerX, centerY, color.RGBA{240, 100, 0, 255})
	case sim.NovaPulse:
		vector.FillCircle(dst, centerX, centerY, 7, color.RGBA{0, 255, 10, 255}, false)
	}
}

func drawPulseTail(dst *ebiten.Image, left, right, top, bottom float32, ink color.Color) {
	var tail vector.Path
	tail.MoveTo(left, top)
	tail.LineTo(right, top)
	tail.LineTo((left+right)/2, bottom)
	tail.Close()
	var opts vector.DrawPathOptions
	opts.ColorScale.ScaleWithColor(ink)
	vector.FillPath(dst, &tail, nil, &opts)
}

func drawPulseOval(dst *ebiten.Image, centerX, centerY float32, ink color.Color) {
	for row := -6; row <= 6; row++ {
		halfWidth := float32(math.Floor(3 * math.Sqrt(1-float64(row*row)/36)))
		vector.FillRect(dst, centerX-halfWidth, centerY+float32(row), halfWidth*2+1, 1, ink, false)
	}
}
