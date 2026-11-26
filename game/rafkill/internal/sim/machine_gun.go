package sim

import "math"

const machineShotSpeed = -21

// The patterns mirror WeaponMachineGun::MakeShot. The starter gun's displayed
// power level 1 is strength 0 in the original C++ and in the Go loadout.
var machinePatterns = [...]struct {
	offsets  []Point
	strength int
}{
	{[]Point{{-8, 0}, {8, 0}}, 1},
	{[]Point{{-9, 0}, {9, 0}, {-4, -1}, {4, -1}, {0, -2}}, 1},
	{[]Point{{-9, -3}, {9, -3}, {-4, -2}, {4, -2}}, 2},
	{[]Point{{7, -3}, {-7, -3}}, 2},
	{[]Point{{-8, -2}, {-5, 0}, {5, 0}, {8, -2}}, 3},
}

func (flight *Flight) fireMachineGun(power, damage int) {
	pattern := machinePatterns[power]
	wave := 0.0
	if power == 4 {
		flight.machineAngle = (flight.machineAngle + 30) % 360
		wave = math.Cos(float64(flight.machineAngle)*math.Pi/180) * 6
	}
	for _, offset := range pattern.offsets {
		position := flight.Player.add(offset)
		if power == 4 {
			position.Horizontal = math.Trunc(position.Horizontal + wave)
		}
		flight.Bullets = append(flight.Bullets, Bullet{
			Pos: position, Velocity: Point{Vertical: machineShotSpeed},
			Friendly: true, Pattern: Machine, Damage: damage, Radius: 1,
			MachineStrength: pattern.strength,
		})
	}
}
