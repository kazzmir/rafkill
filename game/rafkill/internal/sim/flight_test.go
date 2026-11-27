package sim

import (
	"reflect"
	"testing"

	data "github.com/kazzmir/rafkill"
)

func flight(test *testing.T) *Flight {
	test.Helper()
	levels, err := LoadRules(data.Files)
	if err != nil {
		test.Fatal(err)
	}
	return NewFlight(NewShip(2), levels[0], 143)
}

func TestFlightIsDeterministic(test *testing.T) {
	first, second := flight(test), flight(test)
	for tick := 0; tick < 1400; tick++ {
		in := Input{MoveX: float64((tick/80)%3 - 1), Fire: true}
		first.Step(in)
		second.Step(in)
	}
	if len(first.Enemies) == 0 || first.Ship.Credits == 0 {
		test.Fatal("test never encountered or hit a wave")
	}
	if !reflect.DeepEqual(first.Enemies, second.Enemies) || !reflect.DeepEqual(first.Bullets, second.Bullets) || first.Ship != second.Ship {
		test.Fatal("same seed and input diverged")
	}
}

func TestFormationDropsOnlyOnFullClear(test *testing.T) {
	world := flight(test)
	world.groups[1] = 2
	world.groups[2] = 2
	for _, enemy := range []Enemy{{Group: 1}, {Group: 2}} {
		world.leaveGroup(enemy, true)
	}
	if len(world.Drops) != 0 {
		test.Fatal("premature pickup")
	}
	world.leaveGroup(Enemy{Group: 1}, false)
	world.leaveGroup(Enemy{Group: 2}, true)
	if len(world.Drops) != 1 || len(world.groups) != 0 {
		test.Fatal("expected a single group reward")
	}
}

func TestDamageAndBossCompletion(test *testing.T) {
	world := flight(test)
	world.Ship.Shield = 3
	world.damage(12)
	world.damage(12)
	if world.Ship.Shield != 0 || world.Ship.Life != 91 {
		test.Fatal(world.Ship)
	}
	world.Ticks = world.bossAt - 1
	world.Step(Input{})
	if len(world.Enemies) != 1 || !world.Enemies[0].Boss {
		test.Fatal("no boss")
	}
	world.Enemies[0].HP = 0
	world.Step(Input{})
	for range 120 {
		world.Step(Input{})
	}
	if world.Status != Cleared {
		test.Fatal("boss kill did not complete level")
	}
	world = flight(test)
	world.damage(500)
	world.Step(Input{})
	if world.Status != Destroyed {
		test.Fatal("lethal damage did not end flight")
	}
}

func TestAccessoryCyclesWithoutDisablingPrimary(test *testing.T) {
	world := flight(test)
	world.Ship.Accessories = [3]int{18, 0, 20}
	world.Step(Input{Fire: true, Switch: true})
	if world.Accessory() != 20 || world.MassiveCharge() != 1 || len(world.Bullets) != 2 {
		test.Fatal("expected the machine gun's two rounds while the Massive Gun charges")
	}
	world.Step(Input{Switch: true})
	if world.Accessory() != 18 {
		test.Fatal("accessory selection did not skip empty slots")
	}
}

func TestLoadoutAndRepair(test *testing.T) {
	ship := NewShip(2)
	ship.Credits = 1000000
	if ship.BuyWeapon(13) || !ship.BuyWeapon(4) || !ship.BuyWeapon(4) || ship.Power[4] != 1 {
		test.Fatal("slot limit or upgrade")
	}
	for _, index := range []int{17, 18, 19} {
		if !ship.BuyWeapon(index) {
			test.Fatal(index)
		}
	}
	if ship.BuyWeapon(16) || !ship.BuyHull() || ship.Rank != 2 || ship.Accessories != [3]int{} || !ship.Equipped(4) {
		test.Fatal(ship)
	}
	ship.Life -= 7
	credits := ship.Credits
	if !ship.Repair(false) || ship.Life != ship.MaxLife() || ship.Credits != credits-1000 || ship.Repair(false) {
		test.Fatal(ship)
	}
	if !ship.SellWeapon(4) || ship.Equipped(4) || ship.Power[4] != 0 {
		test.Fatal(ship)
	}
}
