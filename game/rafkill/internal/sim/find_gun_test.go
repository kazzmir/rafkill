package sim

import (
	"math"
	"slices"
	"testing"
)

func TestFindGunLeadsButDoesNotHome(test *testing.T) {
	flight := NewGunRange().Flight
	flight.Enemies = []Enemy{{Pos: Point{320, 200}, HP: 100, velocity: Point{Horizontal: 4}}}
	flight.fireFindGun(0, 0)
	if len(flight.Bullets) != 1 {
		test.Fatal("expected one pellet")
	}
	bullet := flight.Bullets[0]
	// Lead by 40 pixels: 4 * sqrt(225) * 2/3. The legacy heading rounds to 80 degrees.
	expected := polar(-80*math.Pi/180, 18)
	if !touching(bullet.Velocity, expected, 1e-9) || bullet.Pos != flight.Player || bullet.Damage != 1 {
		test.Fatalf("unexpected aimed pellet: %+v", bullet)
	}
	flight.Enemies[0].Pos.Horizontal -= 80
	flight.updateBullets()
	if flight.Bullets[0].Velocity != bullet.Velocity {
		test.Fatal("Find Gun pellets must not home after launch")
	}
}

func TestFindGunDistanceWeights(test *testing.T) {
	flight := NewGunRange().Flight
	flight.Player = Point{320, 400}
	// Put the far enemy first to make sure slice order does not drive selection.
	flight.Enemies = []Enemy{{Pos: Point{320, 200}, HP: 100}, {Pos: Point{320, 350}, HP: 100}}
	nearLocks := 0
	const trials = 5000
	for range trials {
		clear(flight.findTargets[:])
		flight.Bullets = flight.Bullets[:0]
		flight.fireFindGun(0, 0)
		if flight.findTargets[0] == flight.Enemies[1].id {
			nearLocks++
		}
	}
	if fraction := float64(nearLocks) / trials; fraction < .77 || fraction > .83 {
		test.Fatalf("near enemy was chosen %.1f%% of the time, want about 80%%", fraction*100)
	}

	clear(flight.findTargets[:])
	flight.fireFindGun(0, 2)
	if flight.findTargets[0] == flight.findTargets[1] || flight.findTargets[2] == 0 {
		test.Fatal("locks should spread across available enemies before reusing one")
	}
}

func TestFindGunRefreshesLockAfterThirdOfASecond(test *testing.T) {
	flight := NewGunRange().Flight
	flight.Enemies = []Enemy{{Pos: Point{320, 100}, HP: 100}}
	flight.Ticks = 10
	flight.fireFindGun(0, 0)
	original := flight.findTargets[0]
	flight.Enemies = append(flight.Enemies, Enemy{Pos: flight.Player, HP: 100})
	flight.Ticks = 29
	flight.fireFindGun(0, 0)
	if flight.findTargets[0] != original {
		test.Fatal("valid lock changed before 20 ticks elapsed")
	}
	flight.Ticks = 30
	flight.fireFindGun(0, 0)
	if flight.findTargets[0] == original || flight.nextFindRefresh != 50 {
		test.Fatal("expected a weighted retarget after 20 ticks")
	}
}

func TestFindGunKeepsLocksThroughCompaction(test *testing.T) {
	flight := NewGunRange().Flight
	flight.Enemies = []Enemy{{Pos: Point{150, 100}, HP: 100}, {Pos: Point{300, 100}, HP: 100}, {Pos: Point{420, 100}, HP: 100}}
	flight.fireFindGun(0, 8)
	if len(flight.Bullets) != 5 || flight.Bullets[4].Damage != 7 {
		test.Fatal("expected five pellets with separately scaled strength")
	}
	locks := flight.findTargets
	removed := flight.Enemies[0].id
	flight.Enemies = slices.Delete(flight.Enemies, 0, 1)
	flight.fireFindGun(0, 8)
	for slot, previous := range locks {
		if flight.findTargets[slot] == removed || (previous != removed && flight.findTargets[slot] != previous) {
			test.Fatalf("slot %d did not retain or replace its lock correctly", slot)
		}
	}
	flight.Enemies = nil
	flight.Bullets = nil
	flight.fireFindGun(0, 8)
	if len(flight.Bullets) != 0 || flight.findTargets != ([5]uint64{}) {
		test.Fatal("Find Gun should clear locks and not fire without targets")
	}
}
