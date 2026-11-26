package sim

const beamGrowth = 63

type beamState struct {
	length, halfWidth, angle int
}

func (state *beamState) resetBurst() {
	state.length = 0
	state.halfWidth = 0
}

// fireBeam follows WeaponBeam::MakeShot: each frame is stationary, grows up
// from the ship, and narrows until the beam must recharge.
func (flight *Flight) fireBeam(index, power int, weapon Weapon) {
	state := &flight.beam
	if state.length == 0 {
		state.halfWidth = 18 + (power+1)*3
		flight.event(ShotSound)
	}
	state.length = min(Height, state.length+beamGrowth)
	state.halfWidth--
	state.angle = (state.angle - 17 + 360) % 360
	flight.Bullets = append(flight.Bullets, Bullet{
		Pos:      Point{flight.Player.Horizontal, flight.Player.Vertical - float64(state.length)/2},
		Friendly: true, Pattern: Beam, Damage: weapon.Damage * (power + 1), Radius: float64(state.halfWidth),
		BeamLength: state.length, BeamAngle: state.angle, BeamPower: power,
	})
	if state.halfWidth <= 1 {
		state.resetBurst()
		flight.cooldown[index] = weapon.Delay
	}
}

func (flight *Flight) hitWithBeam(beam Bullet) {
	halfLength := float64(beam.BeamLength) / 2
	left, right := beam.Pos.Horizontal-beam.Radius, beam.Pos.Horizontal+beam.Radius
	top, bottom := beam.Pos.Vertical-halfLength, beam.Pos.Vertical+halfLength
	for index := range flight.Enemies {
		enemy := &flight.Enemies[index]
		if enemy.HP <= 0 {
			continue
		}
		closest := Point{clamp(enemy.Pos.Horizontal, left, right), clamp(enemy.Pos.Vertical, top, bottom)}
		if enemyHit(enemy, closest, 0) {
			enemy.HP -= beam.Damage
			enemy.Flash = 4
		}
	}
}
