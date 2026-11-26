package sim

import (
	"math"
	"testing"
)

func TestArcFiresTwentySixStrips(test *testing.T) {
	flight := NewGunRange().Flight
	flight.Player = Point{320.5, 425.6}
	flight.fireArc(15)
	if len(flight.Bullets) != 26 {
		test.Fatalf("got %d strips, want 26", len(flight.Bullets))
	}
	for index, bullet := range flight.Bullets {
		angle := float64(2+index/2*7) * math.Pi / 180
		horizontal := math.Sin(angle)
		if index%2 == 1 {
			horizontal = -horizontal
		}
		expectedPos := Point{math.Trunc(320 + horizontal*4), math.Trunc(425 - math.Cos(angle)*12)}
		expectedVelocity := Point{horizontal / (4.8 / 8), -13.76}
		if bullet.Pos != expectedPos || !touching(bullet.Velocity, expectedVelocity, 1e-9) || bullet.Damage != 15 || bullet.Radius != 2 || bullet.Pattern != Arc {
			test.Fatalf("strip %d: unexpected projectile %+v", index, bullet)
		}
	}
}

func TestArcPowerCadenceAndHitbox(test *testing.T) {
	rangeState := NewGunRange()
	rangeState.Targets = false
	for range Weapons {
		if Weapons[rangeState.WeaponIndex].Pattern == Arc {
			break
		}
		rangeState.CycleWeapon(1)
	}
	rangeState.AdjustPower(12)
	if rangeState.Power != 12 {
		test.Fatal("Arc should not have a gameplay power cap")
	}
	for tick := 1; tick <= 15; tick++ {
		rangeState.Step(Input{Fire: true})
		if fired := len(rangeState.Flight.Events) > 0; fired != (tick == 1 || tick == 15) {
			test.Fatalf("unexpected firing cadence at tick %d", tick)
		}
	}
	bullet := rangeState.Flight.Bullets[0]
	if bullet.Damage != 25 {
		test.Fatalf("got damage %d, want 25", bullet.Damage)
	}
	target := Enemy{Hull: 4, Pos: bullet.Pos.add(Point{Vertical: 15})}
	if !projectileHits(&target, bullet) {
		test.Fatal("Arc's tall hitbox did not reach the target")
	}
	target.Pos = bullet.Pos.add(Point{Horizontal: 15})
	if projectileHits(&target, bullet) {
		test.Fatal("Arc's hitbox should be narrow")
	}
}
