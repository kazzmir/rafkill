package sim

import (
	"fmt"
	"io/fs"
	"strconv"
	"strings"
)

const StageCount = 8

type Rules struct{ Hulls, Guns, Moves []int }

func LoadRules(files fs.FS) ([StageCount]Rules, error) {
	var levels [StageCount]Rules
	for i := range levels {
		name := fmt.Sprintf("data/level%d.lev", i+1)
		raw, err := fs.ReadFile(files, name)
		if err != nil {
			return levels, err
		}
		levels[i], err = parseRules(string(raw))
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
		for _, v := range strings.Fields(values) {
			n, err := strconv.Atoi(v)
			if err != nil || n < 0 || n >= field.max {
				return level, fmt.Errorf("invalid %s value %q", key, v)
			}
			*field.dest = append(*field.dest, n)
		}
	}
	if len(level.Hulls)*len(level.Guns)*len(level.Moves) == 0 {
		return level, fmt.Errorf("missing hull, gun, or movement rules")
	}
	return level, nil
}

type Ship struct {
	Stage, Difficulty, Rank int
	Life, Shield, Credits   int
	Guns                    [5]int // 1-based indices in Weapons; zero means empty
	Accessories             [3]int
	Power                   [WeaponCount]int
}

func NewShip(difficulty int) Ship {
	return Ship{Stage: 1, Difficulty: difficulty, Rank: 1, Life: 100, Shield: 100, Guns: [5]int{1}}
}

func (s Ship) MaxLife() int   { return 50 + s.Rank*50 }
func (s Ship) MaxShield() int { return [4]int{0, 100, 150, 250}[s.Rank] }
func (s Ship) Slots() int     { return s.Rank + 2 }

const (
	Machine = iota
	Spread
	Beam
	Seeker
	Arc
	Pulse
	Missile
	Swirl
	Chain
	Saber
)

type Weapon struct {
	Name                                string
	Slot, Price, Pattern, Damage, Delay int
}

const WeaponCount = 20

// Slot 5 is the independent accessory bank, selected with Alt.
var Weapons = [WeaponCount]Weapon{
	{"Machine Gun", 0, 23500, Machine, 10, 12}, {"Circle Gun", 0, 27000, Swirl, 8, 14},
	{"Spread Gun", 0, 31500, Spread, 9, 19}, {"Angle Gun", 0, 34500, Arc, 12, 20},
	{"Beam", 1, 36300, Beam, 21, 16}, {"Mini Missile", 1, 31000, Seeker, 17, 25},
	{"Shatter Gun", 1, 39500, Spread, 13, 24}, {"Yehat Gun", 1, 48000, Pulse, 25, 22},
	{"Arc Gun", 2, 32000, Arc, 14, 18}, {"Laser", 2, 36000, Beam, 30, 19}, {"Sticky Gun", 2, 48000, Pulse, 32, 28},
	{"Missile", 3, 45000, Missile, 55, 30}, {"Pulse", 3, 56000, Pulse, 45, 24},
	{"Find Gun", 4, 38500, Seeker, 35, 19}, {"Follow Gun", 4, 60000, Missile, 65, 25}, {"Tractor Beam", 4, 405000, Beam, 105, 15},
	{"Saber Gun", 5, 285000, Saber, 130, 28}, {"Swirl Gun", 5, 92450, Swirl, 29, 21},
	{"Iron Chain", 5, 65500, Chain, 34, 24}, {"Massive Gun", 5, 43000, Pulse, 44, 29},
}

func (s Ship) Equipped(index int) bool {
	for _, equipped := range s.Guns {
		if equipped == index+1 {
			return true
		}
	}
	for _, equipped := range s.Accessories {
		if equipped == index+1 {
			return true
		}
	}
	return false
}

func (s Ship) WeaponCost(index int) (int, bool) {
	w := Weapons[index]
	if s.Equipped(index) {
		return w.Price * (s.Power[index] + 1), s.Power[index] < 4
	}
	if w.Slot == 5 {
		for _, a := range s.Accessories {
			if a == 0 {
				return w.Price, true
			}
		}
		return w.Price, false
	}
	return w.Price, w.Slot < s.Slots()
}

func (s *Ship) BuyWeapon(index int) bool {
	price, available := s.WeaponCost(index)
	if !available || s.Credits < price {
		return false
	}
	s.Credits -= price
	w := Weapons[index]
	switch {
	case s.Equipped(index):
		s.Power[index]++
	case w.Slot < 5:
		if old := s.Guns[w.Slot]; old != 0 {
			s.Power[old-1] = 0
		}
		s.Guns[w.Slot] = index + 1
	default:
		for i, a := range s.Accessories {
			if a == 0 {
				s.Accessories[i] = index + 1
				break
			}
		}
	}
	return true
}

func (s *Ship) SellWeapon(index int) bool {
	if !s.Equipped(index) || Weapons[index].Slot == 0 {
		return false
	}
	s.Credits += Weapons[index].Price * (s.Power[index] + 1) / 2
	s.Power[index] = 0
	for i, id := range s.Guns {
		if id == index+1 {
			s.Guns[i] = 0
		}
	}
	for i, id := range s.Accessories {
		if id == index+1 {
			s.Accessories[i] = 0
		}
	}
	return true
}

func (s Ship) HullCost() int {
	switch s.Rank {
	case 1:
		return 160000
	case 2:
		return 485000
	}
	return 0
}

func (s *Ship) BuyHull() bool {
	cost := s.HullCost()
	if cost == 0 || s.Credits < cost {
		return false
	}
	s.Credits -= cost
	s.Rank++
	for _, id := range s.Accessories {
		if id != 0 {
			s.Power[id-1] = 0
		}
	}
	s.Accessories = [3]int{}
	s.Life = s.MaxLife()
	s.Shield = s.MaxShield()
	return true
}

func (s *Ship) Repair(shield bool) bool {
	if shield && s.Credits >= 3000 && s.Shield < s.MaxShield() {
		s.Credits -= 3000
		s.Shield = min(s.MaxShield(), s.Shield+10)
		return true
	}
	if !shield && s.Credits >= 1000 && s.Life < s.MaxLife() {
		s.Credits -= 1000
		s.Life = min(s.MaxLife(), s.Life+10)
		return true
	}
	return false
}
