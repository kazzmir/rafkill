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

func shopRows(s *sim.Ship, tab int) []shopRow {
	if tab == 0 {
		hull := fmt.Sprintf("%d cr", s.HullCost())
		if s.HullCost() == 0 {
			hull = "MAX RANK"
		}
		return []shopRow{
			{name: "Launch mission", available: true, weapon: -1},
			{"Repair hull", "1,000 cr", s.Life < s.MaxLife() && s.Credits >= 1000, -1, func() bool { return s.Repair(false) }},
			{"Recharge shields", "3,000 cr", s.Shield < s.MaxShield() && s.Credits >= 3000, -1, func() bool { return s.Repair(true) }},
			{"Upgrade hull", hull, s.HullCost() > 0 && s.Credits >= s.HullCost(), -1, s.BuyHull},
			{name: "Return to title", available: true, weapon: -1},
		}
	}
	var rows []shopRow
	for i, w := range sim.Weapons {
		if w.Slot != tab-1 {
			continue
		}
		price, available := s.WeaponCost(i)
		detail := fmt.Sprintf("%d cr", price)
		name := w.Name
		if s.Equipped(i) {
			name = fmt.Sprintf("%s  [Lv %d]", name, s.Power[i]+1)
			if available {
				detail = "UP " + detail
			} else {
				detail = "MAX LEVEL"
			}
		} else if !available {
			detail = "LOCKED"
		}
		rows = append(rows, shopRow{name, detail, available && s.Credits >= price, i, func() bool { return s.BuyWeapon(i) }})
	}
	return rows
}

func (g *game) shop(yield coroutine.YieldFunc, s *sim.Ship) (bool, error) {
	g.audio.song(0)
	tab, row, tick := 0, 0, 0
	status := "Fit your ship before the next sortie."
	g.draw = func(dst *ebiten.Image) { g.drawShop(dst, s, tab, row, tick, status) }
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
		n := int(axis(pressed(ebiten.KeyRight, ebiten.KeyD, ebiten.KeyTab), pressed(ebiten.KeyLeft, ebiten.KeyA)))
		if n != 0 {
			tab = wrap(tab+n, len(shopTabs))
			row = 0
			g.audio.play(menuSFX, .35)
		}
		rows := shopRows(s, tab)
		if n := navigation(); n != 0 {
			row = wrap(row+n, len(rows))
			g.audio.play(menuSFX, .35)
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
				g.audio.play(selectSFX, .4)
				g.save(*s)
			} else {
				status = "Unavailable or insufficient credits."
			}
		} else if pressed(ebiten.KeyBackspace, ebiten.KeyDelete) && item.weapon >= 0 {
			if s.SellWeapon(item.weapon) {
				status = "Weapon sold."
				g.audio.play(selectSFX, .4)
				g.save(*s)
			} else {
				status = "This weapon cannot be sold."
			}
		}
	}
}
