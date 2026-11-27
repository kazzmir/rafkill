package sim

import "math"

type massiveState struct {
	charge, angle int
}

func (flight *Flight) MassiveCharge() int { return flight.massive.charge }

// WeaponMassiveGun refreshes three damaging orbit points on every charge tick.
func (flight *Flight) chargeMassive() {
	state := &flight.massive
	state.charge = min(200, state.charge+1)
	state.angle = (state.angle + 13) % 360
	flight.emitMassive(MassiveOrbit)
}

func (flight *Flight) releaseMassive() {
	flight.emitMassive(MassiveOrb)
	flight.massive = massiveState{}
}

func (flight *Flight) emitMassive(pattern int) {
	state := flight.massive
	strength := state.charge / 20
	if strength == 0 {
		return
	}
	origin := Point{math.Trunc(flight.Player.Horizontal), math.Trunc(flight.Player.Vertical)}
	for phase := range 3 {
		angle := float64((state.angle+phase*120)%360) * math.Pi / 180
		position := origin.add(polar(-angle, 50))
		velocity := Point{}
		if pattern == MassiveOrb {
			velocity = polar(-angle-math.Pi/2, 16)
		}
		flight.Bullets = append(flight.Bullets, Bullet{
			Pos: Point{math.Trunc(position.Horizontal), math.Trunc(position.Vertical)}, Velocity: velocity,
			Friendly: true, Pattern: pattern, Damage: strength, Radius: 8, MassivePhase: phase,
		})
	}
}
