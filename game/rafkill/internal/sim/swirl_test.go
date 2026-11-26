package sim

import "testing"

func TestSwirlChargeAndRadialRelease(test *testing.T) {
	flight := NewGunRange().Flight
	for range 2000 {
		flight.chargeSwirl()
	}
	if flight.SwirlCharge() != 100 || len(flight.Bullets) != 0 {
		test.Fatal("holding fire should charge without emitting shots")
	}
	radius, shades := flight.SwirlRings()
	if radius < 40 || radius > 150 || shades == ([SwirlBands]int{}) {
		test.Fatal("expected animated charge rings")
	}
	flight.releaseSwirl()
	if flight.SwirlCharge() != 0 || len(flight.Bullets) != 120 {
		test.Fatal("release should fire 120 particles and clear the charge")
	}
	for index, bullet := range flight.Bullets {
		if bullet.Pos != flight.Player || bullet.Pattern != SwirlWave || bullet.Radius != 6 || bullet.SwirlLifetime != 25 || !bullet.Friendly {
			test.Fatalf("bad particle %d: %+v", index, bullet)
		}
	}
	if !touching(flight.Bullets[0].Velocity, Point{12, 0}, 1e-9) || !touching(flight.Bullets[30].Velocity, Point{0, -12}, 1e-9) || !touching(flight.Bullets[60].Velocity, Point{-12, 0}, 1e-9) || !touching(flight.Bullets[90].Velocity, Point{0, 12}, 1e-9) {
		test.Fatal("wave must expand in all directions")
	}
}

func TestSwirlChargeAffectsLifetimeAndDamage(test *testing.T) {
	for _, charge := range []int{32, 100} {
		flight := NewGunRange().Flight
		flight.Player = Point{320, 240}
		flight.swirl.charge = charge
		flight.releaseSwirl()
		lifetime := charge / 4
		flight.updateBullets()
		firstDamage := flight.Bullets[0].Damage
		for range lifetime - 2 {
			flight.updateBullets()
		}
		if len(flight.Bullets) == 0 || flight.Bullets[0].Damage != 1 {
			test.Fatal("particles should weaken as they travel")
		}
		if charge == 100 && firstDamage <= 1 {
			test.Fatal("full charge should start with stronger particles")
		}
		flight.updateBullets()
		if len(flight.Bullets) != 0 {
			test.Fatal("particles should disappear when their lifetime runs out")
		}
	}
}
