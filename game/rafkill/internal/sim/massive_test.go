package sim

import (
	"math"
	"testing"
)

func TestMassiveChargesOrbitsAndLaunchesTangentially(test *testing.T) {
	flight := NewGunRange().Flight
	for range 19 {
		flight.chargeMassive()
		flight.updateBullets()
	}
	if flight.MassiveCharge() != 19 || len(flight.Bullets) != 0 {
		test.Fatal("orbs should not appear before twenty ticks")
	}
	flight.chargeMassive()
	flight.updateBullets()
	if len(flight.Bullets) != 3 {
		test.Fatal("expected three orbiting orbs")
	}
	for phase, orb := range flight.Bullets {
		angle := float64((20*13+phase*120)%360) * math.Pi / 180
		expected := flight.Player.add(polar(-angle, 50))
		if orb.Pattern != MassiveOrbit || orb.Pos != (Point{math.Trunc(expected.Horizontal), math.Trunc(expected.Vertical)}) || orb.Velocity != (Point{}) || orb.Damage != 1 {
			test.Fatalf("bad orbit point: %+v", orb)
		}
	}
	for range 210 {
		flight.chargeMassive()
		flight.updateBullets()
	}
	if flight.MassiveCharge() != 200 || len(flight.Bullets) != 3 {
		test.Fatal("charge should cap and orbit points should be refreshed, not accumulate")
	}
	angle := flight.massive.angle
	flight.releaseMassive()
	if flight.MassiveCharge() != 0 || flight.massive.angle != 0 {
		test.Fatal("release should reset charge and orbit angle")
	}
	flight.updateBullets()
	if len(flight.Bullets) != 3 {
		test.Fatal("only the three launched orbs should remain")
	}
	for phase, orb := range flight.Bullets {
		expected := polar(-float64(angle+phase*120)*math.Pi/180-math.Pi/2, 16)
		if orb.Pattern != MassiveOrb || orb.Damage != 10 || !touching(orb.Velocity, expected, 1e-9) {
			test.Fatalf("bad released orb: %+v", orb)
		}
	}
}

func TestMassiveShortChargeAndPiercingRelease(test *testing.T) {
	flight := NewGunRange().Flight
	flight.chargeMassive()
	flight.releaseMassive()
	if len(flight.Bullets) != 0 {
		test.Fatal("short charge should not produce an orb")
	}
	flight.massive = massiveState{charge: 100}
	flight.releaseMassive()
	target := flight.Bullets[0].Pos.add(flight.Bullets[0].Velocity)
	flight.Enemies = []Enemy{{Pos: target, HP: 100}}
	flight.updateBullets()
	if len(flight.Bullets) != 3 || flight.Enemies[0].HP != 95 {
		test.Fatal("released orb should survive a hit")
	}
}
