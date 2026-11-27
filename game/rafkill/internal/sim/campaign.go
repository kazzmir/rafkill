package sim

import (
	"fmt"
	"io/fs"
	"math"
	"strconv"
	"strings"
)

const StageCount = 8

type Rules struct{ Hulls, Guns, Moves []int }

func LoadRules(files fs.FS) ([StageCount]Rules, error) {
	var levels [StageCount]Rules
	for index := range levels {
		name := fmt.Sprintf("data/level%d.lev", index+1)
		raw, err := fs.ReadFile(files, name)
		if err != nil {
			return levels, err
		}
		levels[index], err = parseRules(string(raw))
		if err != nil {
			return levels, fmt.Errorf("%s: %w", name, err)
		}
	}
	return levels, nil
}

func parseRules(raw string) (Rules, error) {
	var level Rules
	fields := map[string]struct {
		dest *[]int
		max  int
	}{"[hull]": {&level.Hulls, 10}, "[guns]": {&level.Guns, 15}, "[move]": {&level.Moves, 9}}
	for _, line := range strings.Split(raw, "\n") {
		line, _, _ = strings.Cut(line, "#")
		key, values, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		field, ok := fields[strings.ToLower(strings.TrimSpace(key))]
		if !ok {
			continue
		}
		for _, value := range strings.Fields(values) {
			number, err := strconv.Atoi(value)
			if err != nil || number < 0 || number >= field.max {
				return level, fmt.Errorf("invalid %s value %q", key, value)
			}
			*field.dest = append(*field.dest, number)
		}
	}
	if len(level.Hulls)*len(level.Guns)*len(level.Moves) == 0 {
		return level, fmt.Errorf("missing hull, gun, or movement rules")
	}
	return level, nil
}

type Ship struct {
	Stage, Difficulty, Rank    int
	Life, Shield, Credits      int
	PowerBonus, PowerBonusGoal float64
	Guns                       [5]int // 1-based indices in Weapons; zero means empty
	Accessories                [3]int
	Power                      [WeaponCount]int
}

func NewShip(difficulty int) Ship {
	return Ship{Stage: 1, Difficulty: difficulty, Rank: 1, Life: 100, Shield: 100, Guns: [5]int{1}}
}

func (ship Ship) MaxLife() int   { return 50 + ship.Rank*50 }
func (ship Ship) MaxShield() int { return [4]int{0, 100, 150, 250}[ship.Rank] }
func (ship Ship) Slots() int     { return ship.Rank + 2 }

const (
	Machine = iota
	Spread
	Beam
	FindGun
	Arc
	Pulse
	Missile
	Swirl
	Chain
	Saber
	Laser
	Radix
	Shatter
	Taurus
	MiniMissile
	ShatterFragment
	Yehat
	StickyBomb
	StickyBlast
	Rocket
	HeavyRocket
	SmallPulse
	LargePulse
	NovaPulse
	Tracker
	TractorBeam
	SwirlWave
	MassiveOrb
	MassiveOrbit
)

type Weapon struct {
	Name                                string
	Slot, Price, Pattern, Damage, Delay int
}

const WeaponCount = 20

// Slot 5 is the independent accessory bank, selected with Alt.
var Weapons = [WeaponCount]Weapon{
	{"Machine Gun", 0, 23500, Machine, 10, 12}, {"Radix Gun", 0, 25000, Radix, 1, 2},
	{"Spread Gun", 0, 31500, Spread, 7, 6}, {"Taurus Gun", 0, 145000, Taurus, 3, 14},
	{"Beam", 1, 36300, Beam, 2, 31}, {"Mini Missile", 1, 31000, MiniMissile, 4, 8},
	{"Shatter Gun", 1, 38000, Shatter, 6, 11}, {"Yehat Gun", 1, 180000, Yehat, 10, 3},
	{"Arc", 2, 43000, Arc, 1, 14}, {"Laser", 2, 36000, Laser, 3, 8}, {"Sticky Bomb", 2, 350000, StickyBomb, 2, 36},
	{"Missile", 3, 45000, Rocket, 20, 18}, {"Pulse", 3, 56000, SmallPulse, 1, 11},
	{"Find Gun", 4, 38500, FindGun, 1, 1}, {"Tracker", 4, 40000, Tracker, 2, 13}, {"Tractor Beam", 4, 405000, TractorBeam, 1, 1},
	{"Saber Gun", 5, 285000, Saber, 0, 1}, {"Swirl Gun", 5, 92450, SwirlWave, 1, 1},
	{"Iron Chain", 5, 65500, Chain, 0, 1}, {"Massive Gun", 5, 43000, MassiveOrb, 1, 1},
}

func (ship Ship) Equipped(index int) bool {
	for _, equipped := range ship.Guns {
		if equipped == index+1 {
			return true
		}
	}
	for _, equipped := range ship.Accessories {
		if equipped == index+1 {
			return true
		}
	}
	return false
}

// MaxPower returns -1 for weapons with no in-game upgrade cap.
func (weapon Weapon) MaxPower() int {
	switch weapon.Pattern {
	case Arc, FindGun:
		return -1
	case Beam:
		return 6
	case Yehat:
		return 10
	case Saber, SwirlWave, Chain, MassiveOrb:
		return 0
	}
	return 4
}

func (weapon Weapon) ClampPower(power int) int {
	limit := weapon.MaxPower()
	if limit < 0 {
		// Keep upgrade prices representable even for uncapped weapons.
		limit = math.MaxInt/weapon.Price - 1
	}
	return max(0, min(power, limit))
}

func (ship Ship) WeaponCost(index int) (int, bool) {
	weapon := Weapons[index]
	if ship.Equipped(index) {
		return weapon.Price * (ship.Power[index] + 1), ship.Power[index] < weapon.ClampPower(ship.Power[index]+1)
	}
	if weapon.Slot == 5 {
		for _, accessory := range ship.Accessories {
			if accessory == 0 {
				return weapon.Price, true
			}
		}
		return weapon.Price, false
	}
	return weapon.Price, weapon.Slot < ship.Slots()
}

func (ship *Ship) BuyWeapon(index int) bool {
	price, available := ship.WeaponCost(index)
	if !available || ship.Credits < price {
		return false
	}
	ship.Credits -= price
	weapon := Weapons[index]
	switch {
	case ship.Equipped(index):
		ship.Power[index]++
	case weapon.Slot < 5:
		if old := ship.Guns[weapon.Slot]; old != 0 {
			// Like the original shop, charge full price before crediting the trade-in.
			ship.creditWeaponSale(old - 1)
		}
		ship.Guns[weapon.Slot] = index + 1
	default:
		for slot, accessory := range ship.Accessories {
			if accessory == 0 {
				ship.Accessories[slot] = index + 1
				break
			}
		}
	}
	return true
}

func (ship *Ship) SellWeapon(index int) bool {
	if !ship.Equipped(index) || Weapons[index].Slot == 0 {
		return false
	}
	ship.creditWeaponSale(index)
	for slot, id := range ship.Guns {
		if id == index+1 {
			ship.Guns[slot] = 0
		}
	}
	for slot, id := range ship.Accessories {
		if id == index+1 {
			ship.Accessories[slot] = 0
		}
	}
	return true
}

func (ship *Ship) creditWeaponSale(index int) {
	ship.Credits += Weapons[index].Price * (ship.Power[index] + 1) / 2
	ship.Power[index] = 0
}

func (ship Ship) HullCost() int {
	switch ship.Rank {
	case 1:
		return 160000
	case 2:
		return 485000
	}
	return 0
}

func (ship *Ship) BuyHull() bool {
	cost := ship.HullCost()
	if cost == 0 || ship.Credits < cost {
		return false
	}
	ship.Credits -= cost
	ship.Rank++
	for _, id := range ship.Accessories {
		if id != 0 {
			ship.Power[id-1] = 0
		}
	}
	ship.Accessories = [3]int{}
	ship.Life = ship.MaxLife()
	ship.Shield = ship.MaxShield()
	return true
}

func (ship *Ship) Repair(shield bool) bool {
	if shield && ship.Credits >= 3000 && ship.Shield < ship.MaxShield() {
		ship.Credits -= 3000
		ship.Shield = min(ship.MaxShield(), ship.Shield+10)
		return true
	}
	if !shield && ship.Credits >= 1000 && ship.Life < ship.MaxLife() {
		ship.Credits -= 1000
		ship.Life = min(ship.MaxLife(), ship.Life+10)
		return true
	}
	return false
}
