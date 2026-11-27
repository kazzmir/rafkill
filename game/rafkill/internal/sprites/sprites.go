// Package sprites draws the original ships and projectiles for both Rafkill programs.
package sprites

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	data "github.com/kazzmir/rafkill"
	"github.com/kazzmir/rafkill/game/rafkill/internal/assets"
	"github.com/kazzmir/rafkill/game/rafkill/internal/sim"
)

const (
	twirlSprite       = 1
	chainCircleSprite = 2
	chainLinkSprite   = 3
	chainHeadSprite   = 139
	hullSprite        = 112
	stickySprite      = 198
)

var (
	amber = color.RGBA{255, 199, 111, 255}
	paper = color.RGBA{224, 234, 246, 255}
	cyan  = color.RGBA{98, 220, 249, 255}
)

type Sheet []*ebiten.Image

func Load() (Sheet, error) {
	contents, err := data.Files.ReadFile("data/raptor.dat")
	if err != nil {
		return nil, err
	}
	objects, err := assets.Archive(contents)
	if err != nil {
		return nil, err
	}
	sheet := make(Sheet, len(objects))
	for index, obj := range objects {
		if obj.Kind == "BMP " {
			pixels, err := assets.Sprite(obj.Data)
			if err != nil {
				return nil, fmt.Errorf("sprite %d: %w", index, err)
			}
			sheet[index] = ebiten.NewImageFromImage(pixels)
		}
	}
	return sheet, nil
}

func (sheet Sheet) DrawShip(dst *ebiten.Image, rank, bank int, position sim.Point, scale float64) {
	sheet.DrawShipAlpha(dst, rank, bank, position, scale, 1)
}

func (sheet Sheet) DrawShipAlpha(dst *ebiten.Image, rank, bank int, position sim.Point, scale, alpha float64) {
	sheet.Draw(dst, hullSprite+(rank-1)*9+4+bank, position.Horizontal, position.Vertical, scale, 0, alpha)
}

func (sheet Sheet) Draw(dst *ebiten.Image, id int, centerX, centerY, scale, rotation, alpha float64) {
	img := sheet[id]
	var opts ebiten.DrawImageOptions
	opts.GeoM.Translate(-float64(img.Bounds().Dx())/2, -float64(img.Bounds().Dy())/2)
	opts.GeoM.Scale(scale, scale)
	opts.GeoM.Rotate(rotation)
	opts.GeoM.Translate(math.Round(centerX), math.Round(centerY))
	opts.ColorScale.ScaleAlpha(float32(alpha))
	dst.DrawImage(img, &opts)
}

func (sheet Sheet) DrawBullet(dst *ebiten.Image, bullet sim.Bullet) {
	posX, posY, radius := float32(bullet.Pos.Horizontal), float32(bullet.Pos.Vertical), float32(bullet.Radius)
	if bullet.Pattern == sim.Swirl {
		sheet.Draw(dst, twirlSprite, bullet.Pos.Horizontal, bullet.Pos.Vertical, 1, float64(bullet.Age)*.2, 1)
		return
	}
	if bullet.Pattern == sim.Chain {
		sheet.drawChain(dst, bullet)
		return
	}
	if !bullet.Friendly {
		vector.FillCircle(dst, posX, posY, radius, color.RGBA{244, 92, 44, 255}, true)
		vector.FillCircle(dst, posX, posY, radius*.48, amber, true)
		return
	}
	switch bullet.Pattern {
	case sim.Beam:
		drawBeam(dst, bullet)
	case sim.Saber:
		drawSaber(dst, bullet)
	case sim.SwirlWave:
		drawSwirlWave(dst, bullet)
	case sim.MassiveOrbit, sim.MassiveOrb:
		drawMassive(dst, bullet)
	case sim.TractorBeam:
		vector.FillCircle(dst, posX, posY, radius, saturatedHue(bullet.TractorHue, 255), false)
	case sim.Arc:
		drawArc(dst, bullet)
	case sim.Laser:
		drawLaser(dst, bullet)
	case sim.StickyBomb:
		sheet.Draw(dst, stickySprite+(bullet.Age+6)%7, bullet.Pos.Horizontal, bullet.Pos.Vertical, 1, 0, 1)
	case sim.StickyBlast:
		size := int(bullet.Radius)
		ink := color.NRGBA{uint8(min(150+size, 255)), uint8(min(size*(bullet.Damage/2), 255)), uint8(min(size*bullet.Damage/3, 255)), 160}
		vector.FillCircle(dst, posX, posY, radius, ink, true)
	case sim.Spread:
		drawSpread(dst, bullet)
	case sim.Taurus:
		vector.FillCircle(dst, posX, posY, radius, taurusTint(bullet.TaurusPower, bullet.TaurusShade), false)
	case sim.Yehat:
		ink := color.RGBA{250, uint8(min(bullet.Damage*5, 255)), uint8(bullet.Damage % 255), 255}
		vector.FillCircle(dst, posX, posY, radius, ink, false)
	case sim.Shatter:
		vector.FillCircle(dst, posX, posY, radius, color.RGBA{255, 20, 30, 255}, false)
	case sim.Machine, sim.Radix, sim.ShatterFragment, sim.FindGun:
		ink := color.RGBA{255, 255, 255, 255}
		switch bullet.MachineStrength {
		case 2:
			ink = color.RGBA{40, 210, 95, 255}
		case 3:
			ink = color.RGBA{216, 133, 242, 255}
		default:
			strength := bullet.MachineStrength % 255
			if strength > 0 {
				ink = color.RGBA{uint8(strength * 11 % 255), uint8((strength*2 + 150) % 255), uint8((strength*14 + 100) % 255), 255}
			}
		}
		vector.FillCircle(dst, posX, posY, radius, ink, true)
	case sim.SmallPulse, sim.LargePulse, sim.NovaPulse:
		drawPulse(dst, bullet)
	case sim.Pulse:
		vector.StrokeCircle(dst, posX, posY, radius, 2, cyan, true)
		vector.FillCircle(dst, posX, posY, radius*.37, paper, true)
	case sim.Rocket, sim.HeavyRocket:
		drawRocket(dst, bullet)
	case sim.MiniMissile:
		posX, posY = float32(math.Trunc(bullet.Pos.Horizontal)), float32(math.Trunc(bullet.Pos.Vertical))
		if bullet.Age > 1 {
			previousX := float32(math.Trunc(bullet.Pos.Horizontal - bullet.Velocity.Horizontal))
			previousY := float32(math.Trunc(bullet.Pos.Vertical - bullet.Velocity.Vertical))
			tailX, tailY := (posX+previousX)/2, (posY+previousY)/2
			vector.StrokeLine(dst, posX, posY, tailX, tailY, 1, color.RGBA{255, 243, 48, 255}, false)
		}
		vector.FillRect(dst, posX, posY, 1, 1, color.RGBA{255, 20, 20, 255}, false)
	case sim.Tracker:
		drawTracker(dst, bullet)
	case sim.Missile:
		vector.StrokeLine(dst, posX, posY, posX-float32(bullet.Velocity.Horizontal), posY-float32(bullet.Velocity.Vertical), 6, amber, true)
		vector.FillCircle(dst, posX, posY, 3, paper, true)
	default:
		vector.StrokeLine(dst, posX, posY, posX-float32(bullet.Velocity.Horizontal), posY-float32(bullet.Velocity.Vertical), radius, cyan, true)
		vector.FillCircle(dst, posX, posY, 1.5, paper, true)
	}
}
