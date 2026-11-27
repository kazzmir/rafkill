package sim

import (
	"slices"
	"testing"
)

func TestKillsEarnPowerDrop(test *testing.T) {
	flight := NewFlight(NewShip(3), Rules{}, 1)
	flight.bossAt = 0
	flight.Step(Input{})
	if flight.Ship.PowerBonusGoal != 1500 || len(flight.Drops) != 0 {
		test.Fatal("expected a difficulty-scaled goal and no timed drop")
	}
	flight.Enemies = []Enemy{{MaxHP: 600}, {MaxHP: 900}}
	flight.Step(Input{})
	if len(flight.Drops) != 1 || flight.Drops[0].Kind != Power || flight.Drops[0].Pos.Vertical != -100 || flight.Drops[0].Pos.Horizontal >= float64(flight.WorldWidth()-25) {
		test.Fatalf("expected a P spawn above the battlefield: %+v", flight.Drops)
	}
	if flight.Ship.PowerBonus != 0 || flight.Ship.PowerBonusGoal != 4500 {
		test.Fatal("earning P should reset charge and triple the next goal")
	}
}

func TestLowHullMakesHealthDropsMoreCommon(test *testing.T) {
	healthy := NewGunRange().Flight
	damaged := NewGunRange().Flight
	healthy.Ship.Life, damaged.Ship.Life = 30, 29
	healthyDrops, damagedDrops := 0, 0
	for range 10000 {
		if healthy.formationReward() == Health {
			healthyDrops++
		}
		if damaged.formationReward() == Health {
			damagedDrops++
		}
	}
	if healthyDrops < 350 || healthyDrops > 550 || damagedDrops < 2200 || damagedDrops > 2600 {
		test.Fatalf("unexpected H drop frequencies: healthy %d, damaged %d", healthyDrops, damagedDrops)
	}
}

func TestPowerPickupUpgradesOneEligibleGun(test *testing.T) {
	flight := NewGunRange().Flight
	flight.Ship.Guns = [5]int{1, 5, 9}
	flight.Ship.Power[0] = Weapons[0].MaxPower()
	flight.Ship.Shield = 30
	flight.Drops = []Drop{{Pos: flight.Player, Kind: Power}}
	flight.updateDrops()
	if flight.Ship.Power[0] != 4 || flight.Ship.Power[4]+flight.Ship.Power[8] != 1 || flight.Ship.Shield != 30 || len(flight.Drops) != 0 {
		test.Fatal("P should upgrade one eligible gun without changing shields")
	}
}

func TestHealthPickupHealsOnlyHull(test *testing.T) {
	flight := NewGunRange().Flight
	flight.Ship.Life, flight.Ship.Shield = 66, 40
	flight.Drops = []Drop{{Pos: flight.Player, Kind: Health}}
	flight.updateDrops()
	if flight.Ship.Life != 86 || flight.Ship.Shield != 40 || !slices.Equal(flight.Events, []Event{HealSound}) {
		test.Fatal("H should restore only hull and play its health sound")
	}
	flight.Drops = []Drop{{Pos: flight.Player, Kind: Health}}
	flight.updateDrops()
	if flight.Ship.Life != flight.Ship.MaxLife() {
		test.Fatal("H should cap at maximum health")
	}
}

func TestCloakLetsShipsAndShotsPassThrough(test *testing.T) {
	flight := NewFlight(NewShip(1), Rules{}, 1)
	flight.Ticks = 500 // Avoid spawning while testing the fuse and collision paths.
	flight.spawnedBoss = true
	flight.bossAt = 0
	flight.Enemies = []Enemy{{Pos: flight.Player, HP: 20, fireAt: 1000}}
	flight.Bullets = []Bullet{{Pos: flight.Player, Damage: 10}}
	flight.Drops = []Drop{{Pos: flight.Player, Kind: Cloak}}
	flight.Step(Input{})
	if flight.CloakTicks != 300 || len(flight.Enemies) != 1 || len(flight.Bullets) != 1 || flight.Ship.Shield != 100 {
		test.Fatal("W should phase through enemies and shots on pickup")
	}
	flight.Enemies = nil
	for range 299 {
		flight.Step(Input{})
	}
	if flight.CloakTicks != 1 || flight.Ship.Shield != 100 {
		test.Fatal("cloak expired too early")
	}
	flight.Bullets = []Bullet{{Pos: flight.Player, Damage: 10}}
	flight.Step(Input{})
	if flight.CloakTicks != 0 || flight.Ship.Shield != 90 || len(flight.Bullets) != 0 {
		test.Fatal("collisions should resume after five seconds")
	}
}
