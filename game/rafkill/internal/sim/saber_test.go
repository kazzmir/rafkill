package sim

import "testing"

func TestSaberChargesThenReleasesFullHeightBeam(test *testing.T) {
	flight := NewGunRange().Flight
	for range 250 {
		flight.stepSaber(true)
	}
	if flight.SaberCharge() != 200 || len(flight.Bullets) != 0 {
		test.Fatal("Saber should charge up to 200 without firing")
	}
	flight.stepSaber(false)
	if len(flight.Bullets) != 0 {
		test.Fatal("release tick should arm the beam before it fires")
	}
	flight.stepSaber(false)
	beam := flight.Bullets[0]
	if beam.Pos != (Point{flight.Player.Horizontal, flight.Player.Vertical - Height/2}) || beam.BeamLength != Height || beam.Radius != 64 || beam.Damage != 64 || beam.Pattern != Saber {
		test.Fatalf("unexpected Saber discharge: %+v", beam)
	}
	flight.Enemies = []Enemy{{Pos: Point{320, 50}, HP: 100}, {Pos: Point{355, 200}, HP: 100}, {Pos: Point{600, 200}, HP: 100}}
	flight.updateBullets()
	if flight.Enemies[0].HP != 36 || flight.Enemies[1].HP != 36 || flight.Enemies[2].HP != 100 {
		test.Fatal("Saber should damage all enemies in its beam")
	}
	flight.Player.Horizontal += 6
	flight.stepSaber(true)
	flight.updateBullets()
	if len(flight.Bullets) != 1 || flight.Bullets[0].Radius != 62 || flight.Bullets[0].Pos.Horizontal != flight.Player.Horizontal {
		test.Fatal("active beam should narrow and follow the ship, even if fire is pressed again")
	}
	for range 31 {
		flight.stepSaber(false)
		flight.updateBullets()
	}
	if len(flight.Bullets) != 0 || flight.SaberCharge() != 0 {
		test.Fatal("Saber discharge did not finish")
	}
}

func TestSaberAccessoryFiresOnRelease(test *testing.T) {
	flight := NewGunRange().Flight
	var saberID int
	for index, weapon := range Weapons {
		if weapon.Pattern == Saber {
			saberID = index + 1
			break
		}
	}
	if saberID == 0 {
		test.Fatal("missing Saber Gun")
	}
	flight.Ship.Accessories[0] = saberID
	for range 30 {
		flight.playerFire(true)
	}
	if flight.SaberCharge() != 30 {
		test.Fatal("equipped Saber did not charge")
	}
	flight.Bullets = nil
	flight.playerFire(false)
	flight.playerFire(false)
	if len(flight.Bullets) != 1 || flight.Bullets[0].Pattern != Saber {
		test.Fatal("equipped Saber did not fire on release")
	}
}
