package sim

import "math"

const spreadShotSpeed = 2.6 * 8

// fireSpread follows WeaponSpreadGun::MakeShot: a center shot plus pairs
// at the integer angle spacing specified by the power level.
func (flight *Flight) fireSpread(power, damage int) {
	origin := Point{math.Trunc(flight.Player.Horizontal), math.Trunc(flight.Player.Vertical)}
	emit := func(position, velocity Point) {
		flight.Bullets = append(flight.Bullets, Bullet{
			Pos: position, Velocity: velocity, Friendly: true, Pattern: Spread, Damage: damage, Radius: 5,
		})
	}
	emit(origin, Point{Vertical: -spreadShotSpeed})
	limit, spacing := (power+1)*30, 50/(power+2)
	for offset := spacing; offset < limit; offset += spacing {
		for _, angle := range [2]int{90 + offset, 90 - offset} {
			direction := polar(-float64((angle+360)%360)*math.Pi/180, 1)
			muzzle := origin.add(direction)
			muzzle = Point{math.Trunc(muzzle.Horizontal), math.Trunc(muzzle.Vertical)}
			emit(muzzle, direction.scale(spreadShotSpeed))
		}
	}
}
