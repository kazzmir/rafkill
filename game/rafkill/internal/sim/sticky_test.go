package sim

import (
	"slices"
	"testing"
)

func TestStickyBombTracksTargetAndExpandsAfterFuse(test *testing.T) {
	flight := NewGunRange().Flight
	flight.Enemies = []Enemy{{Pos: Point{120, 410}, HP: 100}, {Pos: Point{320, 400}, HP: 500}, {Pos: Point{435, 400}, HP: 500}}
	flight.fireStickyBomb(14)
	if bomb := flight.Bullets[0]; bomb.Pos != flight.Player || bomb.Velocity != (Point{Vertical: -11.2}) {
		test.Fatalf("unexpected launch: %+v", bomb)
	}
	flight.updateBullets()
	bomb := flight.Bullets[0]
	if bomb.stickyTarget == 0 || bomb.stickyFuse != 30 || flight.Enemies[1].HP != 500 {
		test.Fatal("bomb did not attach harmlessly")
	}
	flight.Enemies = slices.Delete(flight.Enemies, 0, 1)
	flight.Enemies[0].Pos.Horizontal += 10
	for range 29 {
		flight.updateBullets()
	}
	if held := flight.Bullets[0]; held.Pattern != StickyBomb || held.Pos != flight.Enemies[0].Pos.add(bomb.stickyOffset) {
		test.Fatal("bomb did not track its original target through the fuse")
	}
	flight.updateBullets()
	if blast := flight.Bullets[0]; blast.Pattern != StickyBlast || blast.Radius != 9 || flight.Enemies[0].HP != 486 || flight.Enemies[1].HP != 500 || !slices.Contains(flight.Events, StickySound) {
		test.Fatal("first blast frame should be small and damage the attached target")
	}
	for range 19 {
		flight.updateBullets()
	}
	if flight.Bullets[0].Radius != 123 || flight.Enemies[1].HP >= 500 {
		test.Fatal("growing blast did not reach the second target")
	}
	flight.updateBullets()
	if len(flight.Bullets) != 0 {
		test.Fatal("blast did not expire")
	}
}

func TestStickyBombDetonatesIfTargetDisappears(test *testing.T) {
	flight := NewGunRange().Flight
	flight.Enemies = []Enemy{{Pos: Point{320, 400}, HP: 100}}
	flight.fireStickyBomb(2)
	flight.updateBullets()
	position := flight.Bullets[0].Pos
	flight.Enemies = nil
	flight.updateBullets()
	if blast := flight.Bullets[0]; blast.Pattern != StickyBlast || blast.Pos != position {
		test.Fatal("orphaned bomb should detonate at its last position")
	}
}

func TestStickyBombFiringCadenceAndPower(test *testing.T) {
	for power, interval := range [...]int{36, 33, 30, 27, 24} {
		rangeState := NewGunRange()
		rangeState.Targets = false
		for range Weapons {
			if Weapons[rangeState.WeaponIndex].Pattern == StickyBomb {
				break
			}
			rangeState.CycleWeapon(1)
		}
		rangeState.AdjustPower(power)
		for tick := 0; tick <= interval; tick++ {
			rangeState.Step(Input{Fire: true})
			if fired := slices.Contains(rangeState.Flight.Events, ShotSound); fired != (tick%interval == 0) {
				test.Fatalf("power %d: unexpected firing cadence at tick %d", power+1, tick)
			}
		}
		if rangeState.Flight.Bullets[0].Damage != 2+power*3 {
			test.Fatalf("power %d: incorrect blast strength", power+1)
		}
	}
}
