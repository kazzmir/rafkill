package sim

import "math"

// fireYehat mirrors WeaponYehatGun::MakeShot: two parallel projectiles that
// gain strength with power but retain their original size and speed.
func (flight *Flight) fireYehat(strength int) {
	origin := Point{math.Trunc(flight.Player.Horizontal), math.Trunc(flight.Player.Vertical)}
	for _, offset := range [2]float64{-8, 8} {
		flight.Bullets = append(flight.Bullets, Bullet{
			Pos: origin.add(Point{Horizontal: offset}), Velocity: Point{Vertical: -2.6 * 8},
			Friendly: true, Pattern: Yehat, Damage: strength, Radius: 2,
		})
	}
}

// Yehat_Weapon::Collided pushes the target away from the point of impact,
// using the legacy integer-degree heading and integer object coordinates.
func pushYehatTarget(enemy *Enemy, impact Point) {
	center := Point{math.Trunc(enemy.Pos.Horizontal), math.Trunc(enemy.Pos.Vertical)}
	hit := Point{math.Trunc(impact.Horizontal), math.Trunc(impact.Vertical)}
	delta := center.sub(hit)
	if delta == (Point{}) {
		return
	}
	degrees := math.Trunc(.5 + math.Atan2(-delta.Vertical, delta.Horizontal)*180/math.Pi)
	displacement := polar(-degrees*math.Pi/180, math.Hypot(delta.Horizontal, delta.Vertical)/1.3)
	enemy.Pos = Point{math.Trunc(center.Horizontal + displacement.Horizontal), math.Trunc(center.Vertical + displacement.Vertical)}
}
