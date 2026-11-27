package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/rafkill/game/rafkill/internal/checkpoint"
	"github.com/kazzmir/rafkill/game/rafkill/internal/sim"
	"github.com/kazzmir/rafkill/lib/coroutine"
)

func (session *game) title(yield coroutine.YieldFunc) (*sim.Ship, bool, error) {
	session.audio.song(0)
	choices := []string{"Continue", "Play new", "Load Game", "Options", "Credits", "Quit"}
	selected := 0
	if session.checkpoint == nil {
		selected = 1
	}
	tick := 0
	draw := func(dst *ebiten.Image) {
		session.drawTitleBackdrop(dst)
		entries := make([]menuEntry, len(choices))
		for index, name := range choices {
			entries[index] = menuEntry{name: name, disabled: (index == 0 || index == 2) && session.checkpoint == nil}
		}
		session.art.menuFont.classicRows(dst, 170, 194, 43, 1, selected, tick, true, entries)
		if session.notice != "" {
			centered(dst, session.notice, 320, 458, 13, amber)
		}
	}
	session.draw = draw
	for {
		if err := yield(); err != nil {
			return nil, false, err
		}
		tick++
		if escapePressed() {
			return nil, false, ebiten.Termination
		}
		if direction := navigation(); direction != 0 {
			previous := selected
			for {
				selected = wrap(selected+direction, len(choices))
				if session.checkpoint != nil || (selected != 0 && selected != 2) {
					break
				}
			}
			session.audio.menuSelectionChanged(previous, selected)
		}
		if !accept() {
			continue
		}
		switch selected {
		case 0:
			return session.checkpoint, true, nil
		case 2:
			if session.savePath != "" {
				loaded, err := checkpoint.Read(session.savePath)
				if err != nil {
					session.notice = "Could not load saved game"
					continue
				}
				session.checkpoint = loaded
			}
			return session.checkpoint, true, nil
		case 1:
			difficulty, err := session.chooseDifficulty(yield)
			if err != nil {
				return nil, false, err
			}
			if difficulty != 0 {
				session.difficulty = difficulty
				ship := sim.NewShip(difficulty)
				session.save(ship)
				return &ship, false, nil
			}
		case 3:
			if err := session.options(yield); err != nil {
				return nil, false, err
			}
		case 4:
			if err := session.message(yield, "CREDITS", []string{"Original Rafkill by Jon Rafkind and contributors.", "Go edition built with Ebitengine.", "Original art, sound effects, and tracker music."}); err != nil {
				return nil, false, err
			}
		case 5:
			return nil, false, ebiten.Termination
		}
		session.draw = draw
	}
}

var difficultyNames = []string{"Cadet", "Easy", "Normal", "Hard", "Ace", "Return"}

func (session *game) chooseDifficulty(yield coroutine.YieldFunc) (int, error) {
	selected, tick := session.difficulty-1, 0
	entries := make([]menuEntry, len(difficultyNames))
	for index, name := range difficultyNames {
		entries[index] = menuEntry{name: name}
	}
	session.draw = func(dst *ebiten.Image) {
		session.drawTitleBackdrop(dst)
		session.art.menuFont.draw(dst, "Choose Difficulty", 52, 153, 1, menuGold)
		session.art.menuFont.classicRows(dst, 1, 192, 43, 1, selected, tick, true, entries)
	}
	for {
		if err := yield(); err != nil {
			return 0, err
		}
		tick++
		if escapePressed() {
			return 0, nil
		}
		previous := selected
		selected = wrap(selected+navigation(), len(entries))
		session.audio.menuSelectionChanged(previous, selected)
		if accept() {
			if selected == len(entries)-1 {
				return 0, nil
			}
			return selected + 1, nil
		}
	}
}

func (session *game) options(yield coroutine.YieldFunc) error {
	selected, tick := 0, 0
	draw := func(dst *ebiten.Image) {
		session.drawTitleBackdrop(dst)
		session.art.menuFont.draw(dst, "Options", 52, 154, 1, menuGold)
		entries := []menuEntry{{name: "Fullscreen " + onOff(ebiten.IsFullscreen())}, {name: "Background " + onOff(session.background)}, {name: "Sound " + onOff(!session.audio.muted)}, {name: "Flight Manual"}, {name: "Return to Menu"}}
		session.art.menuFont.classicRows(dst, 1, 197, 44, 1, selected, tick, true, entries)
	}
	session.draw = draw
	for {
		if err := yield(); err != nil {
			return err
		}
		tick++
		if escapePressed() {
			return nil
		}
		previous := selected
		selected = wrap(selected+navigation(), 5)
		session.audio.menuSelectionChanged(previous, selected)
		if !accept() && !pressed(ebiten.KeyLeft, ebiten.KeyRight) {
			continue
		}
		switch selected {
		case 0:
			ebiten.SetFullscreen(!ebiten.IsFullscreen())
		case 1:
			session.background = !session.background
		case 2:
			session.audio.toggle()
		case 3:
			if err := session.message(yield, "FLIGHT MANUAL", []string{"Arrows, WASD or numpad: steer", "Space / Enter: fire    Alt: cycle accessory", "P / Esc / Caps Lock: pause    F11: fullscreen", "Clear formations for bonus pickups.", "Spend credits between stages to upgrade your ship."}); err != nil {
				return err
			}
		case 4:
			return nil
		}
	}
}
