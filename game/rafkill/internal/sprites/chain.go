package sprites

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/rafkill/game/rafkill/internal/sim"
)

func (sheet Sheet) drawChain(dst *ebiten.Image, head sim.Bullet) {
	if head.ChainFrame == 0 {
		return
	}
	const linkCount = 9
	stepX := (head.ChainAnchor.Horizontal - head.Pos.Horizontal) / linkCount
	stepY := (head.ChainAnchor.Vertical - head.Pos.Vertical) / linkCount
	rotation := math.Atan2(stepY, stepX) - math.Pi/2
	for link := range linkCount {
		position := float64(link)
		sheet.Draw(dst, chainCircleSprite, head.Pos.Horizontal+stepX*position, head.Pos.Vertical+stepY*position, 1, 0, 1)
		sheet.Draw(dst, chainLinkSprite, head.Pos.Horizontal+stepX*(position+.5), head.Pos.Vertical+stepY*(position+.5), 1, rotation, 1)
	}
	sheet.Draw(dst, chainHeadSprite+head.ChainFrame-1, head.Pos.Horizontal, head.Pos.Vertical, 1, 0, 1)
}
