package sim

import (
	"math"
	"testing"
)

func TestSpreadGunPatterns(test *testing.T) {
	for power, expected := range []struct{ count, spacing int }{{3, 25}, {7, 16}, {15, 12}, {23, 10}, {37, 8}} {
		flight := NewGunRange().Flight
		flight.Player = Point{320.7, 425.4}
		flight.fireSpread(power, 7)
		if len(flight.Bullets) != expected.count {
			test.Fatalf("power %d: got %d shots, want %d", power+1, len(flight.Bullets), expected.count)
		}
		center := flight.Bullets[0]
		if center.Pos != (Point{320, 425}) || center.Velocity != (Point{Vertical: -20.8}) {
			test.Fatalf("unexpected center shot: %+v", center)
		}
		for index, bullet := range flight.Bullets {
			if !bullet.Friendly || bullet.Pattern != Spread || bullet.Radius != 5 || bullet.Damage != 7 {
				test.Fatalf("power %d, bullet %d: %+v", power+1, index, bullet)
			}
			if index == 0 {
				continue
			}
			angle := float64(((index+1)/2)*expected.spacing) * math.Pi / 180
			horizontal := 20.8 * math.Sin(angle)
			if index%2 == 1 {
				horizontal = -horizontal
			}
			velocity := Point{horizontal, -20.8 * math.Cos(angle)}
			if !touching(bullet.Velocity, velocity, 1e-9) {
				test.Fatalf("power %d, bullet %d: got velocity %+v, want %+v", power+1, index, bullet.Velocity, velocity)
			}
		}
	}
}

func TestSpreadGunWaitsFiveTicks(test *testing.T) {
	rangeState := NewGunRange()
	rangeState.Targets = false
	for range Weapons {
		if Weapons[rangeState.WeaponIndex].Pattern == Spread {
			break
		}
		rangeState.CycleWeapon(1)
	}
	for tick := 1; tick <= 7; tick++ {
		rangeState.Step(Input{Fire: true})
		fired := len(rangeState.Flight.Events) > 0
		if fired != (tick == 1 || tick == 7) {
			test.Fatalf("tick %d: fired = %v", tick, fired)
		}
	}
}
