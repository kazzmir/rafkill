// Rafkill is a Go and Ebitengine port of the original vertical shooter.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	data "github.com/kazzmir/rafkill"
	"github.com/kazzmir/rafkill/game/rafkill/internal/checkpoint"
	"github.com/kazzmir/rafkill/game/rafkill/internal/sim"
	"github.com/kazzmir/rafkill/lib/coroutine"
)

type game struct {
	loop       *coroutine.Coroutine
	draw       func(*ebiten.Image)
	art        *art
	audio      *mixer
	levels     [sim.StageCount]sim.Rules
	savePath   string
	checkpoint *sim.Ship
	difficulty int
	background bool
	notice     string
}

func main() {
	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir = "."
	}
	savePath := flag.String("save", filepath.Join(configDir, "rafkill", "checkpoint.json"), "checkpoint path (empty disables saving)")
	mute := flag.Bool("mute", false, "disable audio initialization")
	low := flag.Bool("l", false, "disable scrolling terrain")
	fullscreen := flag.Bool("fullscreen", false, "start in fullscreen mode")
	flag.Parse()
	g, err := newGame(*savePath, *mute, !*low)
	if err != nil {
		log.Fatal(err)
	}
	ebiten.SetWindowTitle("Rafkill")
	ebiten.SetWindowSize(960, 720)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetCursorMode(ebiten.CursorModeHidden)
	ebiten.SetFullscreen(*fullscreen)
	err = ebiten.RunGame(g)
	g.loop.Stop()
	_ = g.loop.Run()
	g.audio.close()
	if err != nil {
		log.Fatal(err)
	}
}

func newGame(path string, mute, background bool) (*game, error) {
	g := &game{savePath: path, background: background, difficulty: 2}
	var err error
	g.levels, err = sim.LoadRules(data.Files)
	if err != nil {
		return nil, err
	}
	g.art, err = loadArt()
	if err != nil {
		return nil, err
	}
	g.audio, err = loadMixer(mute)
	if err != nil {
		return nil, err
	}
	if path != "" {
		g.checkpoint, err = checkpoint.Read(path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("continue: %v", err)
			g.notice = "Could not read checkpoint"
		}
	}
	g.loop = coroutine.MakeCoroutine(g.run)
	return g, nil
}

func (g *game) Layout(_, _ int) (int, int) { return sim.Width, sim.Height }
func (g *game) Draw(dst *ebiten.Image) {
	if g.draw != nil {
		g.draw(dst)
	}
}
func (g *game) Update() error {
	if pressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}
	return g.loop.Run()
}

func pressed(keys ...ebiten.Key) bool {
	for _, key := range keys {
		if inpututil.IsKeyJustPressed(key) {
			return true
		}
	}
	return false
}
func held(keys ...ebiten.Key) bool {
	for _, key := range keys {
		if ebiten.IsKeyPressed(key) {
			return true
		}
	}
	return false
}
func accept() bool { return pressed(ebiten.KeyEnter, ebiten.KeyNumpadEnter, ebiten.KeySpace) }
func axis(positive, negative bool) float64 {
	var v float64
	if positive {
		v++
	}
	if negative {
		v--
	}
	return v
}
func navigation() int {
	if pressed(ebiten.KeyDown, ebiten.KeyS, ebiten.KeyX, ebiten.KeyNumpad2) {
		return 1
	}
	if pressed(ebiten.KeyUp, ebiten.KeyW, ebiten.KeyNumpad8) {
		return -1
	}
	return 0
}
func wrap(i, n int) int { return (i%n + n) % n }

func (g *game) save(s sim.Ship) {
	g.checkpoint = &s
	if g.savePath == "" {
		return
	}
	if err := checkpoint.Write(g.savePath, s); err != nil {
		log.Printf("saving: %v", err)
		g.notice = "Could not write checkpoint"
	}
}

var difficultyNames = [...]string{"Cadet", "Easy", "Normal", "Hard", "Ace"}

func (g *game) run(yield coroutine.YieldFunc) error {
	for {
		ship, shop, err := g.title(yield)
		if err != nil {
			return err
		}
		if err := g.campaign(yield, *ship, shop); err != nil {
			return err
		}
	}
}

func (g *game) title(yield coroutine.YieldFunc) (*sim.Ship, bool, error) {
	choice := 1
	if g.checkpoint != nil {
		choice = 0
	}
	g.audio.song(0)
	g.draw = func(dst *ebiten.Image) { g.drawTitle(dst, choice) }
	for {
		if err := yield(); err != nil {
			return nil, false, err
		}
		if pressed(ebiten.KeyEscape) {
			return nil, false, ebiten.Termination
		}
		if n := navigation(); n != 0 {
			choice = wrap(choice+n, 6)
			g.audio.play(menuSFX, .35)
		}
		change := int(axis(pressed(ebiten.KeyRight, ebiten.KeyD), pressed(ebiten.KeyLeft, ebiten.KeyA)))
		if choice == 2 && change != 0 {
			g.difficulty = wrap(g.difficulty-1+change, 5) + 1
		}
		if !accept() {
			continue
		}
		g.audio.play(selectSFX, .35)
		switch choice {
		case 0:
			if g.checkpoint != nil {
				return g.checkpoint, true, nil
			}
		case 1:
			s := sim.NewShip(g.difficulty)
			g.save(s)
			return &s, false, nil
		case 2:
			g.difficulty = wrap(g.difficulty, 5) + 1
		case 3:
			if err := g.options(yield); err != nil {
				return nil, false, err
			}
			g.draw = func(dst *ebiten.Image) { g.drawTitle(dst, choice) }
		case 4:
			if err := g.message(yield, "FLIGHT MANUAL", []string{"Arrows, WASD or numpad: steer", "Space / Enter: fire    Alt: cycle accessory", "P / Esc: pause    F11: fullscreen", "Clear whole formations for bonus pickups.", "Spend credits between stages to upgrade your ship."}); err != nil {
				return nil, false, err
			}
			g.draw = func(dst *ebiten.Image) { g.drawTitle(dst, choice) }
		case 5:
			return nil, false, ebiten.Termination
		}
	}
}

func (g *game) options(yield coroutine.YieldFunc) error {
	choice := 0
	g.draw = func(dst *ebiten.Image) {
		g.drawTitleBackdrop(dst)
		panel(dst, 130, 210, 380, 212)
		label(dst, "OPTIONS", 157, 237, 24, amber)
		menuRows(dst, 157, 280, 328, 30, choice, []string{fmt.Sprintf("Terrain: %s", onOff(g.background)), fmt.Sprintf("Sound: %s", onOff(!g.audio.muted)), "Back"})
	}
	for {
		if err := yield(); err != nil {
			return err
		}
		if pressed(ebiten.KeyEscape) {
			return nil
		}
		choice = wrap(choice+navigation(), 3)
		if accept() || pressed(ebiten.KeyLeft, ebiten.KeyRight) {
			switch choice {
			case 0:
				g.background = !g.background
			case 1:
				g.audio.toggle()
			case 2:
				return nil
			}
		}
	}
}

func onOff(on bool) string {
	if on {
		return "ON"
	}
	return "OFF"
}

func (g *game) campaign(yield coroutine.YieldFunc, s sim.Ship, visitShop bool) error {
	for {
		if visitShop {
			launch, err := g.shop(yield, &s)
			if err != nil {
				return err
			}
			if !launch {
				return nil
			}
		}
		visitShop = true
		result, finished, err := g.fly(yield, s)
		if err != nil {
			return err
		}
		if !finished {
			continue
		}
		if result.Stage == sim.StageCount {
			g.audio.song(0)
			g.draw = g.drawTitleBackdrop
			return g.message(yield, "CAMPAIGN COMPLETE", []string{fmt.Sprintf("All eight sectors cleared.  Credits: %d", result.Credits), "Your last checkpoint is available from the title."})
		}
		result.Stage++
		s = result
		g.save(s)
	}
}

func (g *game) fly(yield coroutine.YieldFunc, s sim.Ship) (sim.Ship, bool, error) {
	bg, err := g.art.background(s.Stage)
	if err != nil {
		return s, false, err
	}
	defer bg.Deallocate()
	w := sim.NewFlight(s, g.levels[s.Stage-1], rand.Uint64())
	g.audio.song((s.Stage-1)%5 + 1)
	g.audio.play(fightSFX, .4)
	pause := false
	g.draw = func(dst *ebiten.Image) { g.drawFlight(dst, bg, w, pause) }
	for {
		if err := yield(); err != nil {
			return s, false, err
		}
		if pressed(ebiten.KeyP, ebiten.KeyEscape) {
			pause = !pause
			continue
		}
		if pause {
			if pressed(ebiten.KeyQ) {
				return s, false, nil
			}
			continue
		}
		w.Step(sim.Input{
			X:    axis(held(ebiten.KeyRight, ebiten.KeyD, ebiten.KeyNumpad6), held(ebiten.KeyLeft, ebiten.KeyA, ebiten.KeyNumpad4)),
			Y:    axis(held(ebiten.KeyDown, ebiten.KeyS, ebiten.KeyX, ebiten.KeyNumpad2), held(ebiten.KeyUp, ebiten.KeyW, ebiten.KeyNumpad8)),
			Fire: held(ebiten.KeySpace, ebiten.KeyEnter, ebiten.KeyNumpadEnter), Switch: pressed(ebiten.KeyAltLeft, ebiten.KeyAltRight),
		})
		for _, e := range w.Events {
			switch e {
			case sim.ShotSound:
				g.audio.play(shotSFX, .16)
			case sim.ExplodeSound:
				g.audio.play(boomSFX, .38)
			case sim.PickupSound:
				g.audio.play(powerSFX, .38)
			case sim.HealSound:
				g.audio.play(healthSFX, .38)
			case sim.HitSound:
				g.audio.play(hitSFX, .42)
			case sim.BossSound:
				g.audio.play(warningSFX, .48)
			}
		}
		if w.Status == sim.Destroyed {
			for range 45 {
				if err := yield(); err != nil {
					return s, false, err
				}
				for i := range w.Bursts {
					w.Bursts[i].Age++
				}
			}
			err := g.message(yield, "SHIP LOST", []string{"Returning to the hangar with your pre-flight loadout."})
			return s, false, err
		}
		if w.Status == sim.Cleared {
			return w.Ship, true, nil
		}
	}
}
