package sim

import "math"

const (
	taurusSpeed  = -1.65 * 8
	taurusRadius = 26
)

// fireTaurus mirrors WeaponAngle::MakeShot. All pellets start at the ship
// center, with a different phase for their orbit around the moving volley.
func (flight *Flight) fireTaurus(power, damage int) {
	center := Point{math.Trunc(flight.Player.Horizontal), math.Trunc(flight.Player.Vertical)}
	for angle := 0; angle < 360; angle += 8 {
		flight.Bullets = append(flight.Bullets, Bullet{
			Pos: center, Velocity: Point{Vertical: taurusSpeed}, Friendly: true, Pattern: Taurus,
			Damage: damage, Radius: 2, TaurusPower: power, TaurusShade: (angle / 8) % 20,
			taurusCenter: center, taurusPhase: (angle + 90) % 360,
		})
	}
}

// moveTaurus follows Angle::MoveMe, applying a fresh offset each tick instead
// of adding the orbit offset to the projectile's velocity.
func (bullet *Bullet) moveTaurus() {
	offset := polar(-float64(bullet.taurusPhase)*math.Pi/180, taurusRadius)
	bullet.taurusPhase = (bullet.taurusPhase + 20) % 360
	bullet.taurusCenter = bullet.taurusCenter.add(bullet.Velocity)
	bullet.Pos = Point{
		math.Trunc(bullet.taurusCenter.Horizontal) + math.Trunc(offset.Horizontal),
		math.Trunc(bullet.taurusCenter.Vertical) + math.Trunc(offset.Vertical),
	}
}
