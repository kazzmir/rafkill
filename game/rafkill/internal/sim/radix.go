package sim

import "math"

const radixShotSpeed = 2.9 * 8

// fireRadix mirrors WeaponMachineCircleGun::MakeShot. Positive angles turn
// counterclockwise on screen, so the vertical velocity uses negative sine.
func (flight *Flight) fireRadix(power int) {
	flight.radixAngle = (flight.radixAngle + 20) % 360
	halfSpread := 30 + power*2
	for offset := -halfSpread; offset < halfSpread; offset += 7 - power {
		strength := 3
		if offset != 0 {
			distance := max(offset, -offset)
			strength = max(1, min(3, (power+1)*11/distance))
		}
		angle := float64(flight.radixAngle+offset) * math.Pi / 180
		flight.Bullets = append(flight.Bullets, Bullet{
			Pos: flight.Player, Velocity: polar(-angle, radixShotSpeed),
			Friendly: true, Pattern: Radix, Damage: strength, Radius: 1,
			MachineStrength: strength,
		})
	}
}
