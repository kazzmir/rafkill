package sim

import "testing"

func beamRange(test *testing.T) *GunRange {
	test.Helper()
	rangeState := NewGunRange()
	for range Weapons {
		if Weapons[rangeState.WeaponIndex].Pattern == Beam {
			return rangeState
		}
		rangeState.CycleWeapon(1)
	}
	test.Fatal("no beam in weapon catalog")
	return nil
}

func TestBeamGrowsFromShipAndWidensWithPower(test *testing.T) {
	rangeState := beamRange(test)
	flight := rangeState.Flight
	rangeState.Step(Input{Fire: true})
	beam := flight.Bullets[0]
	if beam.BeamLength != 63 || beam.Radius != 20 || beam.Velocity != (Point{}) || beam.Pos.Vertical+float64(beam.BeamLength)/2 != flight.Player.Vertical {
		test.Fatalf("unexpected initial beam: %+v", beam)
	}
	for range 7 {
		rangeState.Step(Input{Fire: true, MoveX: 1})
	}
	if beam := flight.Bullets[0]; len(flight.Bullets) != 1 || beam.BeamLength != Height || beam.Pos.Horizontal != flight.Player.Horizontal || beam.Radius != 13 {
		test.Fatalf("beam did not grow, narrow, and follow the ship: %+v", flight.Bullets)
	}
	rangeState.AdjustPower(6)
	rangeState.Step(Input{Fire: true})
	if beam := flight.Bullets[0]; beam.Radius != 38 || beam.BeamLength != 63 || beam.Damage != 14 {
		test.Fatalf("unexpected full-power beam: %+v", beam)
	}
	rangeState.Step(Input{})
	if len(flight.Bullets) != 0 {
		test.Fatal("beam persisted after release")
	}
}

func TestBeamPiercesAndRecharges(test *testing.T) {
	rangeState := beamRange(test)
	flight := rangeState.Flight
	flight.Enemies = []Enemy{
		{Pos: Point{320, 379}, HP: 100, MaxHP: 100},
		{Pos: Point{320, 388}, HP: 100, MaxHP: 100},
		{Pos: Point{390, 388}, HP: 100, MaxHP: 100},
	}
	rangeState.Step(Input{Fire: true})
	if rangeState.Damage != 4 || flight.Enemies[0].Flash == 0 || flight.Enemies[1].Flash == 0 || flight.Enemies[2].Flash != 0 {
		test.Fatal("beam did not pierce both targets within its reach")
	}
	for range 19 {
		rangeState.Step(Input{Fire: true})
	}
	if len(flight.Bullets) != 1 || flight.Bullets[0].Radius != 1 {
		test.Fatal("beam did not narrow to two pixels")
	}
	for range 30 {
		rangeState.Step(Input{Fire: true})
		if len(flight.Bullets) != 0 {
			test.Fatal("beam fired while recharging")
		}
	}
	rangeState.Step(Input{Fire: true})
	if len(flight.Bullets) != 1 || flight.Bullets[0].BeamLength != 63 {
		test.Fatal("beam did not restart after recharging")
	}
}
