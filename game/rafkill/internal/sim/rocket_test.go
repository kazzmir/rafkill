package sim

import "testing"

func TestMissileOriginalVolleys(test *testing.T) {
	for power, counts := range [...]struct{ normal, heavy int }{{1, 0}, {2, 0}, {3, 0}, {4, 4}, {0, 3}} {
		flight := NewGunRange().Flight
		flight.Player = Point{320.8, 425.5}
		flight.fireRockets(power, 20)
		normal, heavy := 0, 0
		for _, rocket := range flight.Bullets {
			if rocket.Velocity != (Point{Vertical: -16}) || !rocket.Friendly {
				test.Fatalf("power %d: unexpected launch %+v", power+1, rocket)
			}
			switch rocket.Pattern {
			case Rocket:
				normal++
				if rocket.Damage != 20 || rocket.Pos.Vertical != 425 {
					test.Fatalf("bad normal rocket: %+v", rocket)
				}
			case HeavyRocket:
				heavy++
				if rocket.Damage != 40 {
					test.Fatalf("bad heavy rocket: %+v", rocket)
				}
			default:
				test.Fatalf("unexpected projectile: %+v", rocket)
			}
		}
		if normal != counts.normal || heavy != counts.heavy {
			test.Fatalf("power %d: got %d normal and %d heavy rockets", power+1, normal, heavy)
		}
		if power == 3 {
			fifth := flight.Bullets[4]
			sixth := flight.Bullets[5]
			if fifth.Pos != (Point{320, 420}) || sixth.Pos != (Point{305, 430}) {
				test.Fatal("wrong fourth-level heavy rocket offsets")
			}
		}
	}
}

func TestMissileCadenceAndNoHoming(test *testing.T) {
	for power, interval := range [...]int{18, 18, 16, 16, 16} {
		rangeState := NewGunRange()
		for range Weapons {
			if Weapons[rangeState.WeaponIndex].Pattern == Rocket {
				break
			}
			rangeState.CycleWeapon(1)
		}
		rangeState.AdjustPower(power)
		rangeState.Flight.Enemies = []Enemy{{Pos: Point{380, 300}, HP: 100, MaxHP: 100}}
		for tick := 0; tick <= interval; tick++ {
			rangeState.Step(Input{Fire: true})
			if fired := len(rangeState.Flight.Events) > 0; fired != (tick%interval == 0) {
				test.Fatalf("power %d: unexpected firing cadence at tick %d", power+1, tick)
			}
			for _, rocket := range rangeState.Flight.Bullets {
				if rocket.Velocity != (Point{Vertical: -16}) {
					test.Fatal("rocket steered toward a nearby enemy")
				}
			}
		}
	}
}

func TestMissileHitsAlongTheBody(test *testing.T) {
	origin := Point{320, 400}
	target := Enemy{Hull: 4, Pos: Point{323, 422}}
	if projectileHits(&target, Bullet{Pos: origin, Pattern: Rocket}) {
		test.Fatal("target is beyond the normal rocket's hit points")
	}
	if !projectileHits(&target, Bullet{Pos: origin, Pattern: HeavyRocket}) {
		test.Fatal("heavy rocket should hit along its longer body")
	}
}
