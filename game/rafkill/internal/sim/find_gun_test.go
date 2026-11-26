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

func TestFindGunKeepsLocksThroughCompaction(test *testing.T) {
	flight := NewGunRange().Flight
	flight.Enemies = []Enemy{{Pos: Point{150, 100}, HP: 100}, {Pos: Point{300, 100}, HP: 100}, {Pos: Point{420, 100}, HP: 100}}
	flight.fireFindGun(0, 8)
	if len(flight.Bullets) != 5 || flight.Bullets[4].Damage != 7 {
		test.Fatal("expected five pellets with separately scaled strength")
	}
	locks := flight.findTargets
	flight.Enemies = slices.Delete(flight.Enemies, 0, 1)
	flight.fireFindGun(0, 8)
	if flight.findTargets[0] == locks[0] || flight.findTargets[1] != locks[1] || flight.findTargets[2] != locks[2] {
		test.Fatal("valid locks must persist when an earlier enemy is removed")
	}
	flight.Enemies = nil
	flight.Bullets = nil
	flight.fireFindGun(0, 8)
	if len(flight.Bullets) != 0 || flight.findTargets != ([5]uint64{}) {
		test.Fatal("Find Gun should clear locks and not fire without targets")
	}
}
