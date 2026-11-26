package sim

import (
	"math"
	"testing"
)

func TestMiniMissileLaunchPattern(test *testing.T) {
	for power, count := range []int{2, 4, 8, 10, 14} {
		flight := NewGunRange().Flight
		flight.Player = Point{320.7, 425.6}
		flight.fireMiniMissile(power, 4)
		if len(flight.Bullets) != count {
			test.Fatalf("power %d: got %d shots, want %d", power+1, len(flight.Bullets), count)
		}
		for index, bullet := range flight.Bullets {
			pair := index / 2
			angle := 0.0
			if pair > 0 {
				angle = float64(5+pair*5) * math.Pi / 180
			}
			muzzle := Point{311, 425}
			if index%2 == 1 {
				muzzle.Horizontal = 330
				angle = -angle
			}
			velocity := Point{20.4 * math.Sin(angle), -20.4 * math.Cos(angle)}
			if bullet.Pos != muzzle || !touching(bullet.Velocity, velocity, 1e-9) || !bullet.Friendly || bullet.Pattern != MiniMissile || bullet.Damage != 4 || bullet.Radius != 1 {
				test.Fatalf("power %d, shot %d: %+v", power+1, index, bullet)
			}
		}
		// A nearby off-axis target must not change the missile's heading.
		flight.Enemies = []Enemy{{Pos: Point{250, 375}, HP: 100}}
		flight.updateBullets()
		if len(flight.Bullets) != count || flight.Bullets[0].Pos != (Point{311, 425 - 20.4}) {
			test.Fatalf("mini missile deviated from its straight path at power %d", power+1)
		}
	}
}

func TestMiniMissileCadence(test *testing.T) {
	for power, interval := range []int{4, 4, 4, 3, 3} {
		rangeState := NewGunRange()
		rangeState.Targets = false
		for range Weapons {
			if Weapons[rangeState.WeaponIndex].Pattern == MiniMissile {
				break
			}
			rangeState.CycleWeapon(1)
		}
		rangeState.AdjustPower(power)
		for tick := 0; tick <= 2*interval; tick++ {
			rangeState.Step(Input{Fire: true})
			if fired := len(rangeState.Flight.Events) > 0; fired != (tick%interval == 0) {
				test.Fatalf("power %d, tick %d: fired = %v", power+1, tick, fired)
			}
		}
	}
}
