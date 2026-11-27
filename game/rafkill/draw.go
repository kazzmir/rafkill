package main

import (
	"bytes"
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

func (session *game) drawFlight(screen, world, bg *ebiten.Image, flight *sim.Flight, paused bool) {
	dst := screen
	if world != nil {
		dst = world
	}
	worldWidth := flight.WorldWidth()
	if session.background {
		scroll := int(float64(flight.Ticks)*1.55) % sim.Height
		for left := 0; left < worldWidth; left += sim.Width {
			for _, at := range []int{scroll - sim.Height, scroll} {
				var opts ebiten.DrawImageOptions
				opts.GeoM.Translate(float64(left), float64(at))
				dst.DrawImage(bg, &opts)
			}
		}
		rect(dst, 0, 0, float32(worldWidth), sim.Height, color.NRGBA{0, 0, 12, 55})
	} else {
		dst.Fill(color.RGBA{8, 12, 23, 255})
	}
	for star := 0; star < 50*worldWidth/sim.Width; star++ {
		starX := float32((53*star*star + 97*star + 71) % worldWidth)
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
	}
	for _, drop := range flight.Drops {
		id := coinSprite + drop.Age/3%20
		switch drop.Kind {
		case sim.Health:
			id = healthSprite + drop.Age/3%21
		case sim.Power:
			id = powerSprite + drop.Age/3%14
		case sim.Cloak:
			id = cloakSprite + drop.Age/3%20
		}
		session.art.sprites.Draw(dst, id, drop.Pos.Horizontal, drop.Pos.Vertical, 1, 0, 1)
	}
	for _, bullet := range flight.Bullets {
		session.art.sprites.DrawBullet(dst, bullet)
	}
	if flight.Ship.Life > 0 && (flight.CloakTicks > 0 || (flight.Hit/3)%2 == 0) {
		alpha := 1.0
		if flight.CloakTicks > 0 {
			alpha = .45
			if flight.CloakTicks <= sim.TicksPerSecond && (flight.Ticks/5)%2 == 0 {
				alpha = .75
			}
		}
		session.art.sprites.DrawShipAlpha(dst, flight.Ship.Rank, flight.Bank, flight.Player, 1, alpha)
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
	if world != nil {
		var opts ebiten.DrawImageOptions
		opts.GeoM.Translate(-float64(flight.CameraLeft()), 0)
		screen.DrawImage(world, &opts)
		dst = screen
		drawRadar(dst, flight)
	}
	for _, enemy := range flight.Enemies {
		if enemy.Boss {
			bar(dst, 220, 53, 200, enemy.HP, enemy.MaxHP, amber)
			centered(dst, "SECTOR GUARDIAN", 320, 62, 12, paper)
		}
	}
	if flight.Ship.Life > 0 {
		session.drawClassicHUD(dst, flight)
	}
	if paused {
		session.drawClassicPause(dst)
	}
}
