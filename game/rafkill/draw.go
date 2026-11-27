package main

import (
	"bytes"
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/rafkill/game/rafkill/internal/sim"
	"github.com/kazzmir/rafkill/game/rafkill/internal/sprites"
	"github.com/kazzmir/rafkill/lib/coroutine"
	"golang.org/x/image/font/gofont/gomono"
)

var (
	amber      = color.RGBA{255, 199, 111, 255}
	paper      = color.RGBA{224, 234, 246, 255}
	subdued    = color.RGBA{152, 170, 192, 255}
	cyan       = color.RGBA{98, 220, 249, 255}
	red        = color.RGBA{246, 95, 80, 255}
	panelColor = color.NRGBA{8, 13, 26, 231}
	edgeColor  = color.RGBA{65, 90, 117, 255}
	fontSource = makeFont()
)

func makeFont() *text.GoTextFaceSource {
	source, err := text.NewGoTextFaceSource(bytes.NewReader(gomono.TTF))
	if err != nil {
		panic(err)
	}
	return source
}

func label(dst *ebiten.Image, content string, posX, posY, size float64, ink color.Color) {
	drawLabel(dst, content, posX, posY, size, ink, text.AlignStart)
}
func centered(dst *ebiten.Image, content string, posX, posY, size float64, ink color.Color) {
	drawLabel(dst, content, posX, posY, size, ink, text.AlignCenter)
}
func drawLabel(dst *ebiten.Image, content string, posX, posY, size float64, ink color.Color, align text.Align) {
	opts := &text.DrawOptions{}
	opts.PrimaryAlign = align
	opts.GeoM.Translate(posX, posY)
	opts.ColorScale.ScaleWithColor(ink)
	text.Draw(dst, content, &text.GoTextFace{Source: fontSource, Size: size}, opts)
}

func rect(dst *ebiten.Image, posX, posY, width, height float32, fill color.Color) {
	vector.FillRect(dst, posX, posY, width, height, fill, false)
}
func panel(dst *ebiten.Image, posX, posY, width, height float32) {
	rect(dst, posX, posY, width, height, panelColor)
	rect(dst, posX, posY, width, 2, edgeColor)
	rect(dst, posX, posY+height-1, width, 1, edgeColor)
}

func (session *game) drawTitleBackdrop(dst *ebiten.Image) {
	dst.DrawImage(session.art.title, nil)
}

func (session *game) message(yield coroutine.YieldFunc, title string, lines []string) error {
	prev := session.draw
	session.draw = func(dst *ebiten.Image) {
		if prev != nil {
			prev(dst)
		}
		rect(dst, 0, 0, sim.Width, sim.Height, color.NRGBA{0, 0, 0, 140})
		height := float32(99 + len(lines)*25)
		top := (sim.Height - height) / 2
		panel(dst, 38, top, 564, height)
		centered(dst, title, 320, float64(top)+16, 25, amber)
		for lineIndex, line := range lines {
			centered(dst, line, 320, float64(top)+54+float64(lineIndex)*25, 15, paper)
		}
		centered(dst, "ENTER / ESC  TO CONTINUE", 320, float64(top+height)-32, 13, subdued)
	}
	defer func() { session.draw = prev }()
	for {
		if err := yield(); err != nil {
			return err
		}
		if accept() || escapePressed() {
			return nil
		}
	}
}

func bar(dst *ebiten.Image, posX, posY, width float32, value, maxValue int, fill color.Color) {
	rect(dst, posX, posY, width, 8, color.RGBA{35, 45, 58, 255})
	rect(dst, posX, posY, width*float32(value)/float32(maxValue), 8, fill)
}

func (session *game) drawFlight(dst, bg *ebiten.Image, flight *sim.Flight, paused bool) {
	if session.background {
		scroll := int(float64(flight.Ticks)*1.55) % sim.Height
		for _, at := range []int{scroll - sim.Height, scroll} {
			var opts ebiten.DrawImageOptions
			opts.GeoM.Translate(0, float64(at))
			dst.DrawImage(bg, &opts)
		}
		rect(dst, 0, 0, sim.Width, sim.Height, color.NRGBA{0, 0, 12, 55})
	} else {
		dst.Fill(color.RGBA{8, 12, 23, 255})
	}
	for star := 0; star < 50; star++ {
		starX := float32((53*star*star + 97*star + 71) % sim.Width)
		starY := float32((97*star + 86 + flight.Ticks/(1+star%3)) % sim.Height)
		rect(dst, starX, starY, 1, 1, color.NRGBA{180, 216, 240, byte(55 + 17*(star%8))})
	}
	for _, enemy := range flight.Enemies {
		id, angle := enemySprite+enemy.Hull, 0.0
		if enemy.Boss {
			id = bossSprite
		}
		if enemy.Meteor {
			id = meteorSprite + enemy.Age/4%20
			angle = float64(enemy.Age) * .016
		}
		alpha := 1.0
		if enemy.Flash > 0 {
			alpha = .55
		}
		session.art.sprites.Draw(dst, id, enemy.Pos.Horizontal, enemy.Pos.Vertical, 1, angle, alpha)
		if enemy.Boss {
			bar(dst, 220, 53, 200, enemy.HP, enemy.MaxHP, amber)
			centered(dst, "SECTOR GUARDIAN", 320, 62, 12, paper)
		}
	}
	for _, drop := range flight.Drops {
		id := coinSprite + drop.Age/3%20
		switch drop.Kind {
		case sim.Health:
			id = healthSprite + drop.Age/3%21
		case sim.Power:
			id = powerSprite + drop.Age/3%14
		case sim.WeaponUp:
			id = weaponUpSprite + drop.Age/3%20
		}
		session.art.sprites.Draw(dst, id, drop.Pos.Horizontal, drop.Pos.Vertical, 1, 0, 1)
	}
	for _, bullet := range flight.Bullets {
		session.art.sprites.DrawBullet(dst, bullet)
	}
	if flight.Ship.Life > 0 && (flight.Hit/3)%2 == 0 {
		session.art.sprites.DrawShip(dst, flight.Ship.Rank, flight.Bank, flight.Player, 1)
		if flight.Hit > 0 && flight.Ship.Shield > 0 {
			vector.StrokeCircle(dst, float32(flight.Player.Horizontal), float32(flight.Player.Vertical), 25, 2, cyan, true)
		}
	}
	sprites.DrawSaberCharge(dst, flight.Player, flight.SaberCharge(), flight.Ticks)
	sprites.DrawSwirlCharge(dst, flight)
	for _, burst := range flight.Bursts {
		if burst.Expired() {
			continue
		}
		id := explosionSprite + burst.Age/2
		scale := 1.0
		if burst.Impact {
			scale = .35
		}
		if burst.Large {
			id = largeBurstSprite + min(28, burst.Age/2)
			scale = 1.7
		}
		session.art.sprites.Draw(dst, id, burst.Pos.Horizontal, burst.Pos.Vertical, scale, 0, 1)
	}
	panel(dst, 0, 0, sim.Width, 43)
	label(dst, "HULL", 13, 5, 12, paper)
	label(dst, "SHIELD", 13, 22, 12, paper)
	bar(dst, 68, 9, 110, flight.Ship.Life, flight.Ship.MaxLife(), red)
	bar(dst, 68, 26, 110, flight.Ship.Shield, flight.Ship.MaxShield(), cyan)
	centered(dst, fmt.Sprintf("SECTOR %02d / %02d", flight.Ship.Stage, sim.StageCount), 320, 7, 16, amber)
	bank := "PRIMARY"
	if id := flight.Accessory(); id != 0 {
		bank = "AUX: " + sim.Weapons[id-1].Name
	}
	centered(dst, bank, 320, 25, 11, subdued)
	drawLabel(dst, fmt.Sprintf("%d CR", flight.Ship.Credits), 627, 10, 17, paper, text.AlignEnd)
	if flight.Ticks < 130 {
		panel(dst, 160, 191, 320, 62)
		centered(dst, fmt.Sprintf("ENTERING SECTOR %02d", flight.Ship.Stage), 320, 207, 24, amber)
	}
	if paused {
		rect(dst, 0, 0, sim.Width, sim.Height, color.NRGBA{0, 0, 0, 148})
		panel(dst, 105, 179, 430, 119)
		centered(dst, "PAUSED", 320, 193, 28, amber)
		centered(dst, "P / ESC  RESUME     Q  ABORT SORTIE", 320, 253, 16, paper)
	}
}
