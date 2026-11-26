package sim

import (
	"math"
	"testing"
)

func TestTaurusVolleyOrbitsAsItTravels(test *testing.T) {
	flight := NewGunRange().Flight
	flight.Player = Point{320.5, 425.5}
	flight.fireTaurus(4, 15)
	if len(flight.Bullets) != 45 {
		test.Fatalf("got %d pellets, want 45", len(flight.Bullets))
	}
	for index, bullet := range flight.Bullets {
		if bullet.Pos != (Point{320, 425}) || bullet.Velocity != (Point{Vertical: -13.2}) || bullet.taurusPhase != (index*8+90)%360 || bullet.TaurusShade != index%20 || bullet.TaurusPower != 4 || bullet.Damage != 15 || bullet.Radius != 2 {
			test.Fatalf("pellet %d: %+v", index, bullet)
		}
	}
	for tick := 1; tick <= 3; tick++ {
		flight.updateBullets()
		centerY := math.Trunc(425 - float64(tick)*13.2)
		for index, bullet := range flight.Bullets {
			phase := float64((index*8+90+(tick-1)*20)%360) * math.Pi / 180
			expected := Point{320 + math.Trunc(26*math.Cos(phase)), centerY + math.Trunc(-26*math.Sin(phase))}
			if bullet.Pos != expected {
				test.Fatalf("tick %d pellet %d: got %+v, want %+v", tick, index, bullet.Pos, expected)
			}
		}
	}
}

func TestTaurusFiringCadence(test *testing.T) {
	rangeState := NewGunRange()
	rangeState.Targets = false
	for range Weapons {
		if Weapons[rangeState.WeaponIndex].Pattern == Taurus {
			break
		}
		rangeState.CycleWeapon(1)
	}
	rangeState.AdjustPower(2)
	for tick := 1; tick <= 15; tick++ {
		rangeState.Step(Input{Fire: true})
		if fired := len(rangeState.Flight.Events) > 0; fired != (tick == 1 || tick == 15) {
			test.Fatalf("tick %d: fired = %v", tick, fired)
		}
	}
	if rangeState.Flight.Bullets[0].Damage != 9 {
		test.Fatal("power did not scale pellet damage")
	}
}
