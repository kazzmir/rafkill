package main

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/rafkill/game/rafkill/internal/sim"
	"github.com/kazzmir/rafkill/lib/coroutine"
)

var shopTabs = []string{"HULL", "GUN 1", "GUN 2", "GUN 3", "GUN 4", "GUN 5", "AUX"}

type shopRow struct {
	name, detail string
	available    bool
	weapon       int
	act          func() bool
}

func shopRows(ship *sim.Ship, tab int) []shopRow {
	if tab == 0 {
		hull := fmt.Sprintf("%d cr", ship.HullCost())
		if ship.HullCost() == 0 {
			hull = "MAX RANK"
		}
		return []shopRow{
			{name: "Launch mission", available: true, weapon: -1},
			{"Repair hull", "1,000 cr", ship.Life < ship.MaxLife() && ship.Credits >= 1000, -1, func() bool { return ship.Repair(false) }},
			{"Recharge shields", "3,000 cr", ship.Shield < ship.MaxShield() && ship.Credits >= 3000, -1, func() bool { return ship.Repair(true) }},
			{"Upgrade hull", hull, ship.HullCost() > 0 && ship.Credits >= ship.HullCost(), -1, ship.BuyHull},
			{name: "Return to title", available: true, weapon: -1},
		}
	}
	var rows []shopRow
	for index, weapon := range sim.Weapons {
		if weapon.Slot != tab-1 {
			continue
		}
		price, available := ship.WeaponCost(index)
		detail := fmt.Sprintf("%d cr", price)
		name := weapon.Name
		if ship.Equipped(index) {
			name = fmt.Sprintf("%s  [Lv %d]", name, ship.Power[index]+1)
			if available {
				detail = "UP " + detail
			} else {
				detail = "MAX LEVEL"
			}
		} else if !available {
			detail = "LOCKED"
		}
		rows = append(rows, shopRow{name, detail, available && ship.Credits >= price, index, func() bool { return ship.BuyWeapon(index) }})
	}
	return rows
}

func (session *game) shop(yield coroutine.YieldFunc, ship *sim.Ship) (bool, error) {
	session.audio.song(0)
	tab, row, tick := 0, 0, 0
	status := "Fit your ship before the next sortie."
	session.draw = func(dst *ebiten.Image) { session.drawShop(dst, ship, tab, row, tick, status) }
	for {
		if err := yield(); err != nil {
			return false, err
		}
		tick++
		if pressed(ebiten.KeyEscape) {
			return false, nil
		}
		if pressed(ebiten.KeyL) {
			return true, nil
		}
		direction := int(axis(pressed(ebiten.KeyRight, ebiten.KeyD, ebiten.KeyTab), pressed(ebiten.KeyLeft, ebiten.KeyA)))
		if direction != 0 {
			tab = wrap(tab+direction, len(shopTabs))
			row = 0
			session.audio.play(menuSFX, .35)
		}
		rows := shopRows(ship, tab)
		if direction := navigation(); direction != 0 {
			row = wrap(row+direction, len(rows))
			session.audio.play(menuSFX, .35)
		}
		item := rows[row]
		if accept() {
			if tab == 0 && row == 0 {
				return true, nil
			}
			if tab == 0 && row == len(rows)-1 {
				return false, nil
			}
			if item.available && item.act != nil && item.act() {
				status = "Purchase complete."
				session.audio.play(selectSFX, .4)
				session.save(*ship)
			} else {
				status = "Unavailable or insufficient credits."
			}
		} else if pressed(ebiten.KeyBackspace, ebiten.KeyDelete) && item.weapon >= 0 {
			if ship.SellWeapon(item.weapon) {
				status = "Weapon sold."
				session.audio.play(selectSFX, .4)
				session.save(*ship)
			} else {
				status = "This weapon cannot be sold."
			}
		}
	}
}
