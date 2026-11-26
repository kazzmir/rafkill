package sim

import "math"

const miniMissileSpeed = 2.55 * 8

// fireMiniMissile mirrors WeaponMiniMissle::MakeShot. The two launch points
// are fixed; each additional pair angles inward before crossing paths.
func (flight *Flight) fireMiniMissile(power, damage int) {
	origin := Point{math.Trunc(flight.Player.Horizontal), math.Trunc(flight.Player.Vertical)}
	emit := func(offset, angle float64) {
		flight.Bullets = append(flight.Bullets, Bullet{
			Pos:      origin.add(Point{Horizontal: offset}),
			Velocity: Point{miniMissileSpeed * math.Sin(angle), -miniMissileSpeed * math.Cos(angle)},
			Friendly: true, Pattern: MiniMissile, Damage: damage, Radius: 1,
		})
	}
	for pair := 0; pair <= power*3/2; pair++ {
		angle := 0.0
		if pair > 0 {
			angle = float64(5+pair*5) * math.Pi / 180
		}
		emit(-9, angle)
		emit(10, -angle)
	}
}
