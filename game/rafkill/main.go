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
	session, err := newGame(*savePath, *mute, !*low)
	if err != nil {
		log.Fatal(err)
	}
	ebiten.SetTPS(sim.TicksPerSecond)
	ebiten.SetWindowTitle("Rafkill")
	ebiten.SetWindowSize(960, 720)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetCursorMode(ebiten.CursorModeHidden)
	ebiten.SetFullscreen(*fullscreen)
	err = ebiten.RunGame(session)
	session.loop.Stop()
	_ = session.loop.Run()
	session.audio.close()
	if err != nil {
		log.Fatal(err)
	}
}

func newGame(path string, mute, background bool) (*game, error) {
	session := &game{savePath: path, background: background, difficulty: 2}
	var err error
	session.levels, err = sim.LoadRules(data.Files)
	if err != nil {
		return nil, err
	}
	session.art, err = loadArt()
	if err != nil {
		return nil, err
	}
	session.audio, err = loadMixer(mute)
	if err != nil {
		return nil, err
	}
	if path != "" {
		session.checkpoint, err = checkpoint.Read(path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("continue: %v", err)
			session.notice = "Could not read checkpoint"
		}
	}
	session.loop = coroutine.MakeCoroutine(session.run)
	return session, nil
}

func (session *game) Layout(_, _ int) (int, int) { return sim.Width, sim.Height }
func (session *game) Draw(dst *ebiten.Image) {
	if session.draw != nil {
		session.draw(dst)
	}
}
func (session *game) Update() error {
	if pressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}
	return session.loop.Run()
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
func accept() bool        { return pressed(ebiten.KeyEnter, ebiten.KeyNumpadEnter, ebiten.KeySpace) }
func escapePressed() bool { return pressed(ebiten.KeyEscape, ebiten.KeyCapsLock) }
func axis(positive, negative bool) float64 {
	var direction float64
	if positive {
		direction++
	}
	if negative {
		direction--
	}
	return direction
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
func wrap(index, count int) int { return (index%count + count) % count }

func (session *game) save(ship sim.Ship) {
	session.checkpoint = &ship
	if session.savePath == "" {
		return
	}
	if err := checkpoint.Write(session.savePath, ship); err != nil {
		log.Printf("saving: %v", err)
		session.notice = "Could not write checkpoint"
	}
}

var difficultyNames = [...]string{"Cadet", "Easy", "Normal", "Hard", "Ace"}

func (session *game) run(yield coroutine.YieldFunc) error {
	for {
		ship, shop, err := session.title(yield)
		if err != nil {
			return err
		}
		if err := session.campaign(yield, *ship, shop); err != nil {
			return err
		}
	}
}

func (session *game) title(yield coroutine.YieldFunc) (*sim.Ship, bool, error) {
	choice := 1
	if session.checkpoint != nil {
		choice = 0
	}
	session.audio.song(0)
	session.draw = func(dst *ebiten.Image) { session.drawTitle(dst, choice) }
	for {
		if err := yield(); err != nil {
			return nil, false, err
		}
		if escapePressed() {
			return nil, false, ebiten.Termination
		}
		if direction := navigation(); direction != 0 {
			choice = wrap(choice+direction, 6)
			session.audio.play(menuSFX, .35)
		}
		change := int(axis(pressed(ebiten.KeyRight, ebiten.KeyD), pressed(ebiten.KeyLeft, ebiten.KeyA)))
		if choice == 2 && change != 0 {
			session.difficulty = wrap(session.difficulty-1+change, 5) + 1
		}
		if !accept() {
			continue
		}
		session.audio.play(selectSFX, .35)
		switch choice {
		case 0:
			if session.checkpoint != nil {
				return session.checkpoint, true, nil
			}
		case 1:
			ship := sim.NewShip(session.difficulty)
			session.save(ship)
			return &ship, false, nil
		case 2:
			session.difficulty = wrap(session.difficulty, 5) + 1
		case 3:
			if err := session.options(yield); err != nil {
				return nil, false, err
			}
			session.draw = func(dst *ebiten.Image) { session.drawTitle(dst, choice) }
		case 4:
			if err := session.message(yield, "FLIGHT MANUAL", []string{"Arrows, WASD or numpad: steer", "Space / Enter: fire    Alt: cycle accessory", "P / Esc / Caps Lock: pause    F11: fullscreen", "Clear whole formations for bonus pickups.", "Spend credits between stages to upgrade your ship."}); err != nil {
				return nil, false, err
			}
			session.draw = func(dst *ebiten.Image) { session.drawTitle(dst, choice) }
		case 5:
			return nil, false, ebiten.Termination
		}
	}
}

func (session *game) options(yield coroutine.YieldFunc) error {
	choice := 0
	session.draw = func(dst *ebiten.Image) {
		session.drawTitleBackdrop(dst)
		panel(dst, 130, 210, 380, 212)
		label(dst, "OPTIONS", 157, 237, 24, amber)
		menuRows(dst, 157, 280, 328, 30, choice, []string{fmt.Sprintf("Terrain: %s", onOff(session.background)), fmt.Sprintf("Sound: %s", onOff(!session.audio.muted)), "Back"})
	}
	for {
		if err := yield(); err != nil {
			return err
		}
		if escapePressed() {
			return nil
		}
		choice = wrap(choice+navigation(), 3)
		if accept() || pressed(ebiten.KeyLeft, ebiten.KeyRight) {
			switch choice {
			case 0:
				session.background = !session.background
			case 1:
				session.audio.toggle()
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

func (session *game) campaign(yield coroutine.YieldFunc, ship sim.Ship, visitShop bool) error {
	for {
		if visitShop {
			launch, err := session.shop(yield, &ship)
			if err != nil {
				return err
			}
			if !launch {
				return nil
			}
		}
		visitShop = true
		result, finished, err := session.fly(yield, ship)
		if err != nil {
			return err
		}
		if !finished {
			continue
		}
		if result.Stage == sim.StageCount {
			session.audio.song(0)
			session.draw = session.drawTitleBackdrop
			return session.message(yield, "CAMPAIGN COMPLETE", []string{fmt.Sprintf("All eight sectors cleared.  Credits: %d", result.Credits), "Your last checkpoint is available from the title."})
		}
		result.Stage++
		ship = result
		session.save(ship)
	}
}

func (session *game) fly(yield coroutine.YieldFunc, ship sim.Ship) (sim.Ship, bool, error) {
	bg, err := session.art.background(ship.Stage)
	if err != nil {
		return ship, false, err
	}
	defer bg.Deallocate()
	flight := sim.NewFlight(ship, session.levels[ship.Stage-1], rand.Uint64())
	session.audio.song((ship.Stage-1)%5 + 1)
	session.audio.play(fightSFX, .4)
	pause := false
	session.draw = func(dst *ebiten.Image) { session.drawFlight(dst, bg, flight, pause) }
	for {
		if err := yield(); err != nil {
			return ship, false, err
		}
		if pressed(ebiten.KeyP) || escapePressed() {
			pause = !pause
			continue
		}
		if pause {
			if pressed(ebiten.KeyQ) {
				return ship, false, nil
			}
			continue
		}
		flight.Step(sim.Input{
			MoveX: axis(held(ebiten.KeyRight, ebiten.KeyD, ebiten.KeyNumpad6), held(ebiten.KeyLeft, ebiten.KeyA, ebiten.KeyNumpad4)),
			MoveY: axis(held(ebiten.KeyDown, ebiten.KeyS, ebiten.KeyX, ebiten.KeyNumpad2), held(ebiten.KeyUp, ebiten.KeyW, ebiten.KeyNumpad8)),
			Fire:  held(ebiten.KeySpace, ebiten.KeyEnter, ebiten.KeyNumpadEnter), Switch: pressed(ebiten.KeyAltLeft, ebiten.KeyAltRight),
		})
		for _, event := range flight.Events {
			switch event {
			case sim.ShotSound:
				session.audio.play(shotSFX, .16)
			case sim.ExplodeSound:
				session.audio.play(boomSFX, .38)
			case sim.PickupSound:
				session.audio.play(powerSFX, .38)
			case sim.HealSound:
				session.audio.play(healthSFX, .38)
			case sim.HitSound:
				session.audio.play(hitSFX, .42)
			case sim.BossSound:
				session.audio.play(warningSFX, .48)
			case sim.StickySound:
				session.audio.play(boomSFX, .38)
			case sim.ShatterSound:
				session.audio.play(shatterSFX, .2)
			}
		}
		if flight.Status == sim.Destroyed {
			for range 45 {
				if err := yield(); err != nil {
					return ship, false, err
				}
				for index := range flight.Bursts {
					flight.Bursts[index].Age++
				}
			}
			err := session.message(yield, "SHIP LOST", []string{"Returning to the hangar with your pre-flight loadout."})
			return ship, false, err
		}
		if flight.Status == sim.Cleared {
			return flight.Ship, true, nil
		}
	}
}
