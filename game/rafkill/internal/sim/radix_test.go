package sim

import (
	"math"
	"testing"
)

func TestRadixFanAtEveryPower(test *testing.T) {
	for power, count := range []int{9, 11, 14, 18, 26} {
		flight := NewGunRange().Flight
		flight.fireRadix(power)
		if len(flight.Bullets) != count {
			test.Fatalf("power %d: got %d shots, want %d", power+1, len(flight.Bullets), count)
		}
		for index, bullet := range flight.Bullets {
			offset := -(30 + power*2) + index*(7-power)
			expectedAngle := float64(20+offset) * math.Pi / 180
			expectedVelocity := Point{23.2 * math.Cos(expectedAngle), -23.2 * math.Sin(expectedAngle)}
			if bullet.Pos != flight.Player || bullet.Radius != 1 || bullet.Pattern != Radix || !bullet.Friendly || !touching(bullet.Velocity, expectedVelocity, 1e-9) {
				test.Fatalf("power %d, bullet %d: %+v", power+1, index, bullet)
			}
			if bullet.Damage != bullet.MachineStrength || bullet.MachineStrength < 1 || bullet.MachineStrength > 3 {
				test.Fatalf("power %d, bullet %d: wrong projectile strength %+v", power+1, index, bullet)
			}
		}
		if power == 0 && (flight.Bullets[0].MachineStrength != 1 || flight.Bullets[3].MachineStrength != 1 || flight.Bullets[4].MachineStrength != 3 || flight.Bullets[5].MachineStrength != 2) {
			test.Fatal("starter fan should mix white, green, and violet pellets")
		}
		if power == 3 && flight.Bullets[9].MachineStrength != 3 {
			test.Fatal("the center pellet must have strength 3")
		}
	}
}

func TestRadixRotatesOnlyWhenFiring(test *testing.T) {
	rangeState := NewGunRange()
	rangeState.CycleWeapon(1)
	rangeState.Targets = false
	flight := rangeState.Flight
	for tick, expectedAngle := range []int{20, 20, 40, 40, 60} {
		rangeState.Step(Input{Fire: true})
		if flight.radixAngle != expectedAngle {
			test.Fatalf("tick %d: got angle %d, want %d", tick, flight.radixAngle, expectedAngle)
		}
	}
	for range 30 {
		rangeState.Step(Input{Fire: true})
	}
	if flight.radixAngle != 0 {
		test.Fatalf("fan did not wrap: angle %d", flight.radixAngle)
	}
}
