package sim

import (
	"reflect"
	"testing"

	data "github.com/kazzmir/rafkill"
)

func flight(t *testing.T) *Flight {
	t.Helper()
	levels, err := LoadRules(data.Files)
	if err != nil {
		t.Fatal(err)
	}
	return NewFlight(NewShip(2), levels[0], 143)
}

func TestFlightIsDeterministic(t *testing.T) {
	a, b := flight(t), flight(t)
	for i := 0; i < 1400; i++ {
		in := Input{X: float64((i/80)%3 - 1), Fire: true}
		a.Step(in)
		b.Step(in)
	}
	if len(a.Enemies) == 0 || a.Ship.Credits == 0 {
		t.Fatal("test never encountered or hit a wave")
	}
	if !reflect.DeepEqual(a.Enemies, b.Enemies) || !reflect.DeepEqual(a.Bullets, b.Bullets) || a.Ship != b.Ship {
		t.Fatal("same seed and input diverged")
	}
}

func TestFormationDropsOnlyOnFullClear(t *testing.T) {
	w := flight(t)
	w.groups[1] = 2
	w.groups[2] = 2
	for _, e := range []Enemy{{Group: 1}, {Group: 2}} {
		w.leaveGroup(e, true)
	}
	if len(w.Drops) != 0 {
		t.Fatal("premature pickup")
	}
	w.leaveGroup(Enemy{Group: 1}, false)
	w.leaveGroup(Enemy{Group: 2}, true)
	if len(w.Drops) != 1 || len(w.groups) != 0 {
		t.Fatal("expected a single group reward")
	}
}

func TestDamageAndBossCompletion(t *testing.T) {
	w := flight(t)
	w.Ship.Shield = 3
	w.damage(12)
	w.damage(12)
	if w.Ship.Shield != 0 || w.Ship.Life != 91 {
		t.Fatal(w.Ship)
	}
	w.Ticks = w.bossAt - 1
	w.Step(Input{})
	if len(w.Enemies) != 1 || !w.Enemies[0].Boss {
		t.Fatal("no boss")
	}
	w.Enemies[0].HP = 0
	w.Step(Input{})
	for range 120 {
		w.Step(Input{})
	}
	if w.Status != Cleared {
		t.Fatal("boss kill did not complete level")
	}
	w = flight(t)
	w.damage(500)
	w.Step(Input{})
	if w.Status != Destroyed {
		t.Fatal("lethal damage did not end flight")
	}
}

func TestAccessoryCyclesWithoutDisablingPrimary(t *testing.T) {
	w := flight(t)
	w.Ship.Accessories = [3]int{18, 0, 20}
	w.Step(Input{Fire: true, Switch: true})
	if w.Accessory() != 20 || len(w.Bullets) != 3 {
		t.Fatal("expected the machine gun's two rounds and one accessory projectile")
	}
	w.Step(Input{Switch: true})
	if w.Accessory() != 18 {
		t.Fatal("accessory selection did not skip empty slots")
	}
}

func TestLoadoutAndRepair(t *testing.T) {
	s := NewShip(2)
	s.Credits = 1000000
	if s.BuyWeapon(13) || !s.BuyWeapon(4) || !s.BuyWeapon(4) || s.Power[4] != 1 {
		t.Fatal("slot limit or upgrade")
	}
	for _, i := range []int{17, 18, 19} {
		if !s.BuyWeapon(i) {
			t.Fatal(i)
		}
	}
	if s.BuyWeapon(16) || !s.BuyHull() || s.Rank != 2 || s.Accessories != [3]int{} || !s.Equipped(4) {
		t.Fatal(s)
	}
	s.Life -= 7
	credits := s.Credits
	if !s.Repair(false) || s.Life != s.MaxLife() || s.Credits != credits-1000 || s.Repair(false) {
		t.Fatal(s)
	}
	if !s.SellWeapon(4) || s.Equipped(4) || s.Power[4] != 0 {
		t.Fatal(s)
	}
}
