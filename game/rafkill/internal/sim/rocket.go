package sim

import "math"

var normalRocketOffsets = [...][]Point{
	{{0, 0}}, {{-10, 0}, {10, 0}}, {{-15, 0}, {15, 0}, {0, 0}},
	{{-15, 0}, {15, 0}, {-25, 0}, {25, 0}}, nil,
}

// WeaponMissle's fourth level intentionally falls through to the fifth:
// it fires four normal rockets plus the center heavy and the final three heavies.
func (flight *Flight) fireRockets(power, damage int) {
	origin := Point{math.Trunc(flight.Player.Horizontal), math.Trunc(flight.Player.Vertical)}
	emit := func(offset Point, pattern, strength int) {
		flight.Bullets = append(flight.Bullets, Bullet{
			Pos: origin.add(offset), Velocity: Point{Vertical: -16}, Friendly: true, Pattern: pattern, Damage: strength,
		})
	}
	for _, offset := range normalRocketOffsets[power] {
		emit(offset, Rocket, damage)
	}
	if power == 3 {
		emit(Point{0, -5}, HeavyRocket, damage*2)
	}
	if power >= 3 {
		for _, offset := range [...]Point{{-15, 5}, {15, 5}, {0, 0}} {
			emit(offset, HeavyRocket, damage*2)
		}
	}
}

func rocketHits(enemy *Enemy, origin Point, offsetX, offsetY float64) bool {
	// The C++ rocket hulls sample both the nose and a point down the body.
	return enemyHit(enemy, origin, 0) || enemyHit(enemy, origin.add(Point{offsetX, offsetY}), 0)
}
