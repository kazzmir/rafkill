package sim

import "math"

const ArcLength = 16

// fireArc mirrors WeaponArc::MakeShot: paired shots start on a shallow
// ellipse above the ship, then drift sideways at a shared upward speed.
func (flight *Flight) fireArc(strength int) {
	origin := Point{math.Trunc(flight.Player.Horizontal), math.Trunc(flight.Player.Vertical)}
	for offset := 2; offset <= 90; offset += 7 {
		for _, heading := range [2]int{90 - offset, 90 + offset} {
			direction := polar(-float64(heading)*math.Pi/180, 1)
			flight.Bullets = append(flight.Bullets, Bullet{
				Pos:      Point{math.Trunc(origin.Horizontal + direction.Horizontal*4), math.Trunc(origin.Vertical + direction.Vertical*12)},
				Velocity: Point{direction.Horizontal / (4.8 / 8), -1.72 * 8},
				Friendly: true, Pattern: Arc, Damage: strength, Radius: 2,
			})
		}
	}
}

func projectileHits(enemy *Enemy, bullet Bullet) bool {
	switch bullet.Pattern {
	case Laser:
		return stripHits(enemy, bullet, bullet.LaserLength())
	case Rocket:
		return rocketHits(enemy, bullet.Pos, 2, 13)
	case HeavyRocket:
		return rocketHits(enemy, bullet.Pos, 3, 20)
	case SmallPulse:
		return enemyHit(enemy, bullet.Pos, 0)
	case LargePulse:
		return pulseHits(enemy, bullet, 65)
	case NovaPulse:
		return pulseHits(enemy, bullet, 45)
	case Arc:
		// Check the strip's rectangular hitbox below.
	default:
		return enemyHit(enemy, bullet.Pos, bullet.Radius)
	}
	return stripHits(enemy, bullet, ArcLength)
}

func stripHits(enemy *Enemy, bullet Bullet, length int) bool {
	halfLength := float64(length) / 2
	closest := Point{
		clamp(enemy.Pos.Horizontal, bullet.Pos.Horizontal-bullet.Radius, bullet.Pos.Horizontal+bullet.Radius),
		clamp(enemy.Pos.Vertical, bullet.Pos.Vertical-halfLength, bullet.Pos.Vertical+halfLength),
	}
	return enemyHit(enemy, closest, 0)
}
