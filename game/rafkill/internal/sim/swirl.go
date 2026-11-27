package sim

import "math"

const SwirlBands = 15

type swirlState struct {
	charge, radius, cursor, direction int
	shades                            [SwirlBands]int
}

func (flight *Flight) SwirlCharge() int { return flight.swirl.charge }

func (flight *Flight) SwirlRings() (int, [SwirlBands]int) {
	return flight.swirl.radius, flight.swirl.shades
}

func (flight *Flight) releaseWeapon(pattern int) {
	switch pattern {
	case Saber:
		flight.stepSaber(false)
	case SwirlWave:
		flight.releaseSwirl()
	case Chain:
		flight.chain = chainState{}
	case MassiveOrb:
		flight.releaseMassive()
	}
}

// WeaponSwirlGun originally animated and charged in Draw. Advance the same
// three substeps per simulation tick so charge is independent of rendering.
func (flight *Flight) chargeSwirl() {
	state := &flight.swirl
	if state.direction == 0 {
		state.radius = 30
		state.cursor = 30 - (SwirlBands - 1)
		state.direction = 1
	}
	if state.charge == 0 {
		state.charge = 1
	}
	for range 3 {
		state.cursor += state.direction
		if state.direction > 0 && state.cursor >= state.radius {
			state.charge = min(100, state.charge+4)
			state.radius = max(40, min(state.radius+1, state.charge*3/2))
			state.direction = -1
		} else if state.direction < 0 && state.cursor <= state.radius-(SwirlBands-1) {
			state.direction = 1
		}
		for index, shade := range state.shades {
			if state.radius-state.cursor == index {
				state.shades[index] = SwirlBands - 1
			} else {
				state.shades[index] = max(0, shade-1)
			}
		}
	}
}

func (flight *Flight) releaseSwirl() {
	state := &flight.swirl
	if state.charge == 0 {
		return
	}
	lifetime := state.charge / 4
	for angle := 0; lifetime > 1 && angle < 360; angle += 3 {
		flight.Bullets = append(flight.Bullets, Bullet{
			Pos:      Point{math.Trunc(flight.Player.Horizontal), math.Trunc(flight.Player.Vertical)},
			Velocity: polar(-float64(angle)*math.Pi/180, 12), Friendly: true, Pattern: SwirlWave,
			Radius: 6, SwirlLifetime: lifetime,
		})
	}
	state.charge = 0
	state.radius = 0
	state.direction = 1
}

func (bullet *Bullet) dissipateSwirl() bool {
	remaining := bullet.SwirlLifetime - bullet.Age
	if remaining <= 0 {
		return false
	}
	scaled := (float64(remaining) + float64(bullet.SwirlLifetime)/2) / 20
	bullet.Damage = max(1, int(scaled*scaled*1.19))
	return true
}
