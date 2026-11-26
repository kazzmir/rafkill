package sim

import "testing"

func yehatRange(test *testing.T) *GunRange {
	test.Helper()
	rangeState := NewGunRange()
	for range Weapons {
		if Weapons[rangeState.WeaponIndex].Pattern == Yehat {
			return rangeState
		}
		rangeState.CycleWeapon(1)
	}
	test.Fatal("Yehat Gun is missing from the catalog")
	return nil
}

func TestYehatFiresTwoStraightShotsAtEveryPower(test *testing.T) {
	rangeState := yehatRange(test)
	rangeState.Targets = false
	flight := rangeState.Flight
	for power := 0; power <= 10; power++ {
		rangeState.AdjustPower(power - rangeState.Power)
		flight.Bullets = nil
		flight.cooldown[rangeState.WeaponIndex] = 0
		rangeState.Step(Input{Fire: true})
		if len(flight.Bullets) != 2 {
			test.Fatalf("power %d: got %d shots", power+1, len(flight.Bullets))
		}
		for index, offset := range [2]float64{-8, 8} {
			bullet := flight.Bullets[index]
			if bullet.Pos != (Point{flight.Player.Horizontal + offset, flight.Player.Vertical - 20.8}) || bullet.Velocity != (Point{Vertical: -20.8}) || bullet.Damage != 10+power*6 || bullet.Radius != 2 || bullet.Pattern != Yehat {
				test.Fatalf("power %d: unexpected projectile %+v", power+1, bullet)
			}
		}
	}
	rangeState.AdjustPower(1)
	if rangeState.Power != 10 {
		test.Fatal("power exceeded level 11")
	}
	for tick := 1; tick <= 3; tick++ {
		rangeState.Step(Input{Fire: true})
		if fired := len(flight.Events) > 0; fired != (tick == 3) {
			test.Fatalf("unexpected firing cadence at tick %d", tick)
		}
	}
}

func TestYehatKnocksTargetAwayOnImpact(test *testing.T) {
	flight := NewGunRange().Flight
	flight.fireYehat(10)
	flight.Enemies = []Enemy{{Pos: Point{302, 404}, HP: 100}}
	flight.updateBullets()
	if target := flight.Enemies[0]; target.HP != 90 || target.Pos != (Point{294, 404}) {
		test.Fatalf("unexpected target after impact: %+v", target)
	}
	if len(flight.Bullets) != 1 || flight.Bullets[0].Pos.Horizontal != 328 {
		test.Fatal("colliding projectile must be consumed, but the other should continue")
	}
}
