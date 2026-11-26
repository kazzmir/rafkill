package sim

import "testing"

func TestPulseOriginalVolleys(test *testing.T) {
	straight := Point{Vertical: -16}
	expected := [...][]struct {
		pattern  int
		offset   float64
		velocity Point
	}{
		{{SmallPulse, -6, straight}, {SmallPulse, 6, straight}},
		{{LargePulse, 0, straight}},
		{{LargePulse, -9, straight}, {LargePulse, 9, straight}},
		{{NovaPulse, 0, Point{3.2, -10.4}}, {LargePulse, 0, straight}, {NovaPulse, 0, Point{-3.2, -10.4}}},
		{{NovaPulse, 0, Point{5.6, -8.8}}, {NovaPulse, 0, Point{2.4, -8.8}}, {NovaPulse, 0, Point{-2.4, -8.8}}, {NovaPulse, 0, Point{-5.6, -8.8}}, {LargePulse, 0, straight}},
	}
	for power, volley := range expected {
		flight := NewGunRange().Flight
		flight.firePulse(power)
		if len(flight.Bullets) != len(volley) {
			test.Fatalf("power %d: got %d shots, want %d", power+1, len(flight.Bullets), len(volley))
		}
		for index, want := range volley {
			bullet := flight.Bullets[index]
			if bullet.Pattern != want.pattern || bullet.Pos != flight.Player.add(Point{Horizontal: want.offset}) || bullet.Velocity != want.velocity || !bullet.Friendly {
				test.Fatalf("power %d shot %d: %+v", power+1, index, bullet)
			}
		}
	}
}

func TestPulsePiercesAndNovaAccelerates(test *testing.T) {
	flight := NewGunRange().Flight
	flight.firePulse(4)
	flight.Enemies = []Enemy{{Pos: Point{308, 410}, HP: 100}, {Pos: Point{328, 405}, HP: 100}}
	flight.updateBullets()
	if len(flight.Bullets) != 5 || len(flight.Bursts) == 0 || !flight.Bursts[0].Impact || flight.Enemies[0].HP >= 100 || flight.Enemies[1].HP >= 100 {
		test.Fatal("pulse projectiles should damage targets without being consumed")
	}
	if nova := flight.Bullets[0]; !touching(nova.Velocity, Point{5.6, -9}, 1e-9) || !touching(nova.Pos, flight.Player.add(Point{5.6, -9}), 1e-9) {
		test.Fatalf("nova did not accelerate before moving: %+v", nova)
	}
	if flight.Bullets[4].Velocity.Vertical != -16 {
		test.Fatal("large pulse should not accelerate")
	}
}

func TestPulseCadence(test *testing.T) {
	for power, interval := range [...]int{11, 13, 14, 15, 16} {
		rangeState := NewGunRange()
		rangeState.Targets = false
		for range Weapons {
			if Weapons[rangeState.WeaponIndex].Pattern == SmallPulse {
				break
			}
			rangeState.CycleWeapon(1)
		}
		rangeState.AdjustPower(power)
		for tick := 0; tick <= interval; tick++ {
			rangeState.Step(Input{Fire: true})
			if fired := len(rangeState.Flight.Events) > 0; fired != (tick%interval == 0) {
				test.Fatalf("power %d tick %d: unexpected cadence", power+1, tick)
			}
		}
	}
}
