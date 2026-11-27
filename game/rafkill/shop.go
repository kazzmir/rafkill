package main

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/rafkill/game/rafkill/internal/sim"
	"github.com/kazzmir/rafkill/game/rafkill/internal/sprites"
	"github.com/kazzmir/rafkill/lib/coroutine"
)

type shopPage int

const (
	shopMain shopPage = iota
	shopWeapons
	shopHull
	shopBank
)

type shopItem struct {
	menuEntry
	weapon int // 1-based ID, or zero for non-weapon rows
	action func() bool
}

func shopItems(ship *sim.Ship, page shopPage, bank int) []shopItem {
	plain := func(name string) shopItem { return shopItem{menuEntry: menuEntry{name: name}} }
	switch page {
	case shopMain:
		return []shopItem{plain("Weapon Menu"), plain("Hull Menu"), plain("Save Game"), plain("Next Level"), plain("Main Menu")}
	case shopWeapons:
		var items []shopItem
		for slot := 0; slot < ship.Slots(); slot++ {
			name := fmt.Sprintf("Weapon Bay %d", slot+1)
			if id := ship.Guns[slot]; id != 0 {
				name += ": " + sim.Weapons[id-1].Name
			}
			items = append(items, plain(name))
		}
		return append(items, plain("Accessories"), plain("Return"))
	case shopHull:
		items := []shopItem{
			{menuEntry: menuEntry{"Buy Life 1,000", ship.Life >= ship.MaxLife() || ship.Credits < 1000}, action: func() bool { return ship.Repair(false) }},
			{menuEntry: menuEntry{"Buy Shield 3,000", ship.Shield >= ship.MaxShield() || ship.Credits < 3000}, action: func() bool { return ship.Repair(true) }},
			{menuEntry: menuEntry{"Maxout Life", ship.Life >= ship.MaxLife() || ship.Credits < 1000}, action: func() bool { return repairAll(ship, false) }},
			{menuEntry: menuEntry{"Maxout Shield", ship.Shield >= ship.MaxShield() || ship.Credits < 3000}, action: func() bool { return repairAll(ship, true) }},
		}
		if cost := ship.HullCost(); cost > 0 {
			items = append(items, shopItem{menuEntry: menuEntry{fmt.Sprintf("Buy Next Hull %d", cost), ship.Credits < cost}, action: ship.BuyHull})
		}
		return append(items, plain("Return"))
	case shopBank:
		var items []shopItem
		for index, weapon := range sim.Weapons {
			if weapon.Slot != bank {
				continue
			}
			cost, available := ship.WeaponCost(index)
			title := fmt.Sprintf("%s %d", weapon.Name, cost)
			if ship.Equipped(index) {
				if available {
					title = fmt.Sprintf("%s +1  %d", weapon.Name, cost)
				} else {
					title = weapon.Name + " (Equipped)"
				}
			}
			items = append(items, shopItem{menuEntry: menuEntry{title, !available || ship.Credits < cost}, weapon: index + 1, action: func() bool { return ship.BuyWeapon(index) }})
		}
		return append(items, plain("Return"))
	}
	return nil
}

func repairAll(ship *sim.Ship, shield bool) bool {
	changed := false
	for ship.Repair(shield) {
		changed = true
	}
	return changed
}

func (session *game) shop(yield coroutine.YieldFunc, ship *sim.Ship) (bool, error) {
	session.audio.introSong()
	page := shopMain
	bank, selected, tick := 0, 0, 0
	status := ""
	previewTarget := 0
	var preview *sim.GunRange
	previewFrame := ebiten.NewImage(sim.Width, sim.Height)
	defer previewFrame.Deallocate()
	session.draw = func(dst *ebiten.Image) {
		dst.DrawImage(session.art.shop, nil)
		title := "Buy Menu"
		switch page {
		case shopWeapons:
			title = "Weapon Menu"
		case shopHull:
			title = "Hull Menu"
		case shopBank:
			title = fmt.Sprintf("Weapon Bay %d", bank+1)
			if bank == 5 {
				title = "Accessories"
			}
		}
		font := session.art.menuFont
		font.draw(dst, title, 52, 40, 1, menuGold)
		font.draw(dst, fmt.Sprintf("Score %d", ship.Credits), 52, 85, 1, menuGold)
		items := shopItems(ship, page, bank)
		entries := make([]menuEntry, len(items))
		for index, item := range items {
			entries[index] = item.menuEntry
		}
		font.classicRows(dst, 1, 130, 42, .85, selected, tick, false, entries)
		if page == shopBank {
			session.drawWeaponPreview(dst, previewFrame, preview, ship, items[selected].weapon)
		}
		if status != "" {
			label(dst, status, 54, 420, 14, amber)
		}
		if page == shopHull {
			label(dst, fmt.Sprintf("Hull %d/%d   Shield %d/%d", ship.Life, ship.MaxLife(), ship.Shield, ship.MaxShield()), 54, 385, 14, paper)
		}
		label(dst, fmt.Sprintf("Sector %02d   Enter: select   Esc: back   L: launch", ship.Stage), 54, 452, 12, paper)
	}
	back := func() bool {
		switch page {
		case shopMain:
			return false
		case shopBank:
			page = shopWeapons
			selected = min(bank, ship.Slots())
		default:
			page = shopMain
			selected = 0
		}
		status = ""
		return true
	}
	for {
		if err := yield(); err != nil {
			return false, err
		}
		tick++
		if escapePressed() {
			if !back() {
				return false, nil
			}
			continue
		}
		if pressed(ebiten.KeyL) {
			return true, nil
		}
		items := shopItems(ship, page, bank)
		if direction := navigation(); direction != 0 {
			previous := selected
			selected = wrap(selected+direction, len(items))
			status = ""
			if page == shopMain {
				session.audio.menuSelectionChanged(previous, selected)
			}
		}
		item := items[selected]
		if accept() {
			switch page {
			case shopMain:
				switch selected {
				case 0:
					page = shopWeapons
					selected = 0
				case 1:
					page = shopHull
					selected = 0
				case 2:
					session.notice = ""
					session.save(*ship)
					status = "Game saved."
					if session.savePath == "" {
						status = "Checkpoint kept for this session."
					}
					if session.notice != "" {
						status = session.notice
					}
				case 3:
					return true, nil
				case 4:
					return false, nil
				}
			case shopWeapons:
				if selected == len(items)-1 {
					back()
				} else {
					bank = selected
					if bank == ship.Slots() {
						bank = 5
					}
					page = shopBank
					selected = 0
				}
			default:
				switch {
				case selected == len(items)-1:
					back()
				case !item.disabled && item.action != nil && item.action():
					selected = min(selected, len(shopItems(ship, page, bank))-1)
					session.save(*ship)
					status = "Purchase complete."
					previewTarget = 0
				default:
					status = "Unavailable or insufficient credits."
				}
			}
		} else if pressed(ebiten.KeyDelete, ebiten.KeyBackspace) && item.weapon != 0 {
			if ship.SellWeapon(item.weapon - 1) {
				session.save(*ship)
				status = "Weapon sold."
				previewTarget = 0
			} else {
				status = "This weapon cannot be sold."
			}
		}
		if page != shopBank {
			previewTarget = 0
			preview = nil
			continue
		}
		id := shopItems(ship, page, bank)[selected].weapon
		if id != previewTarget {
			previewTarget = id
			preview = nil
			if id != 0 {
				preview = sim.NewGunRange()
				preview.CycleWeapon(id - 1)
				preview.AdjustPower(ship.Power[id-1])
				preview.Flight.Player.Vertical = 350
			}
		}
		if preview != nil {
			pattern := sim.Weapons[preview.WeaponIndex].Pattern
			chargeTicks := 100
			if pattern == sim.Saber || pattern == sim.SwirlWave || pattern == sim.MassiveOrb {
				chargeTicks = 220
			}
			preview.Step(sim.Input{Fire: preview.Flight.Ticks%(chargeTicks+50) < chargeTicks})
		}
	}
}

func (session *game) drawWeaponPreview(dst, frame *ebiten.Image, preview *sim.GunRange, ship *sim.Ship, weaponID int) {
	frame.Fill(color.Black)
	position := sim.Point{Horizontal: 320, Vertical: 350}
	if preview != nil {
		flight := preview.Flight
		for _, bullet := range flight.Bullets {
			session.art.sprites.DrawBullet(frame, bullet)
		}
		sprites.DrawSaberCharge(frame, position, flight.SaberCharge(), flight.Ticks)
		sprites.DrawSwirlCharge(frame, flight)
	}
	session.art.sprites.DrawShip(frame, ship.Rank, 0, position, 1)
	crop := frame.SubImage(image.Rect(230, 0, 410, sim.Height)).(*ebiten.Image)
	var opts ebiten.DrawImageOptions
	opts.GeoM.Translate(460, 0)
	dst.DrawImage(crop, &opts)
	for inset := 0; inset < 7; inset++ {
		shade := uint8(255 - inset*11)
		ink := color.RGBA{shade, shade, shade, 255}
		edge := float32(inset)
		rect(dst, 460+edge, edge, 180-2*edge, 1, ink)
		rect(dst, 460+edge, 479-edge, 180-2*edge, 1, ink)
		rect(dst, 460+edge, edge, 1, 480-2*edge, ink)
		rect(dst, 639-edge, edge, 1, 480-2*edge, ink)
	}
	if weaponID != 0 {
		centered(dst, sim.Weapons[weaponID-1].Name, 550, 408, 13, amber)
	}
	centered(dst, "DEL: sell equipped gun", 550, 435, 11, paper)
}
