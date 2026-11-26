package sim

import "testing"

func TestStarterMachineGunUsesOriginalMuzzles(test *testing.T) {
	rangeState := NewGunRange()
	rangeState.Targets = false
	flight := rangeState.Flight
	origin := flight.Player
	rangeState.Step(Input{Fire: true})
	if len(flight.Bullets) != 2 {
		test.Fatalf("expected two bullets, got %d", len(flight.Bullets))
	}
	for index, offset := range []float64{-8, 8} {
		bullet := flight.Bullets[index]
		if bullet.Pos != (Point{origin.Horizontal + offset, origin.Vertical - 21}) || bullet.Velocity != (Point{Vertical: -21}) || bullet.Radius != 1 || bullet.MachineStrength != 1 {
			test.Fatalf("bullet %d: %+v", index, bullet)
		}
	}
	rangeState.Step(Input{})
	if flight.Bullets[0].Pos.Horizontal != origin.Horizontal-8 || flight.Bullets[1].Pos.Horizontal != origin.Horizontal+8 {
		test.Fatal("machine gun bullets should keep their horizontal separation")
	}
}

func TestMachineGunUpgradePatterns(test *testing.T) {
	for power, want := range []struct{ count, strength int }{{2, 1}, {5, 1}, {4, 2}, {2, 2}, {4, 3}} {
		rangeState := NewGunRange()
		rangeState.AdjustPower(power)
		rangeState.Step(Input{Fire: true})
		bullets := rangeState.Flight.Bullets
		if len(bullets) != want.count {
			test.Fatalf("power %d: got %d bullets, want %d", power+1, len(bullets), want.count)
		}
		for _, bullet := range bullets {
			if bullet.MachineStrength != want.strength || bullet.Velocity != (Point{Vertical: -21}) {
				test.Fatalf("power %d: unexpected bullet %+v", power+1, bullet)
			}
		}
	}
}
