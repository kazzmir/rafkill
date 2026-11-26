package sim

import "math"

const pulseImpactTicks = 8

func (burst Burst) Expired() bool {
	if burst.Impact {
		return burst.Age >= pulseImpactTicks
	}
	return burst.Age >= 60
}

var pulseIntervals = [...]int{11, 13, 14, 15, 16}

// firePulse follows WeaponPulse::MakeShot, including the order of the nova
// and large shots in the mixed volleys.
func (flight *Flight) firePulse(power int) {
	origin := Point{math.Trunc(flight.Player.Horizontal), math.Trunc(flight.Player.Vertical)}
	emit := func(pattern int, offset float64, velocity Point) {
		strength, radius := 3, 6.0
		switch pattern {
		case SmallPulse:
			strength, radius = 1, 2
		case NovaPulse:
			radius = 7
		}
		flight.Bullets = append(flight.Bullets, Bullet{
			Pos: origin.add(Point{Horizontal: offset}), Velocity: velocity,
			Friendly: true, Pattern: pattern, Damage: strength, Radius: radius,
		})
	}
	straight := Point{Vertical: -16}
	switch power {
	case 0:
		emit(SmallPulse, -6, straight)
		emit(SmallPulse, 6, straight)
	case 1:
		emit(LargePulse, 0, straight)
	case 2:
		emit(LargePulse, -9, straight)
		emit(LargePulse, 9, straight)
	case 3:
		emit(NovaPulse, 0, Point{3.2, -10.4})
		emit(LargePulse, 0, straight)
		emit(NovaPulse, 0, Point{-3.2, -10.4})
	case 4:
		for _, sideways := range [...]float64{5.6, 2.4, -2.4, -5.6} {
			emit(NovaPulse, 0, Point{sideways, -8.8})
		}
		emit(LargePulse, 0, straight)
	}
}

func (bullet Bullet) isPlayerPulse() bool {
	return bullet.Pattern == SmallPulse || bullet.Pattern == LargePulse || bullet.Pattern == NovaPulse
}

func pulseHits(enemy *Enemy, bullet Bullet, spacing int) bool {
	if enemyHit(enemy, bullet.Pos, 0) {
		return true
	}
	for angle := 0; angle < 360; angle += spacing {
		point := bullet.Pos.add(polar(-float64(angle)*math.Pi/180, bullet.Radius))
		if enemyHit(enemy, point, 0) {
			return true
		}
	}
	return false
}
