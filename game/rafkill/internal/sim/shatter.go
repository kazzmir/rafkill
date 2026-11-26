package sim

import "math"

// fireShatter follows WeaponShatter::MakeShot: one red shell with a radius
// equal to its strength, launched straight up from the center of the ship.
func (flight *Flight) fireShatter(strength int) {
	flight.Bullets = append(flight.Bullets, Bullet{
		Pos:      Point{math.Trunc(flight.Player.Horizontal), math.Trunc(flight.Player.Vertical)},
		Velocity: Point{Vertical: -2.1 * 8}, Friendly: true, Pattern: Shatter, Damage: strength, Radius: float64(strength),
	})
}

// Shatter::destroy emits white machine-gun fragments that can survive
// multiple hits. They do not reflect: that part of Bounce::Damage is disabled.
func (flight *Flight) shatter(fragments []Bullet, shell Bullet) []Bullet {
	flight.event(ShatterSound)
	for range shell.Damage * 4 {
		angle := float64(flight.rng.IntN(360)) * math.Pi / 180
		speed := 8 + float64(flight.rng.IntN(20))/5
		fragments = append(fragments, Bullet{
			Pos: shell.Pos, Velocity: polar(-angle, speed), Friendly: true, Pattern: ShatterFragment,
			Damage: 1, Radius: 1, MachineStrength: 1, fragmentHits: shell.Damage/3 + 1,
		})
	}
	return fragments
}
