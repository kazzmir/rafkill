package sim

import "math"

const saberMaxCharge = 200

type saberState struct {
	charge, taper int
	firing        bool
}

func (flight *Flight) SaberCharge() int { return flight.saber.charge }

// WeaponSaber charges while held, arms on release, and then runs through
// its full-height discharge even if the player presses fire again.
func (flight *Flight) stepSaber(held bool) {
	state := &flight.saber
	if state.firing {
		state.taper += 2
		peak := state.charge / 3
		if state.taper >= peak {
			*state = saberState{}
			return
		}
		halfWidth := peak - state.taper + 1
		flight.Bullets = append(flight.Bullets, Bullet{
			Pos:      Point{math.Trunc(flight.Player.Horizontal), math.Trunc(flight.Player.Vertical) - Height/2},
			Friendly: true, Pattern: Saber, Damage: 2 * (halfWidth / 2), Radius: float64(halfWidth), BeamLength: Height,
		})
		return
	}
	if held {
		state.charge = min(saberMaxCharge, state.charge+1)
	} else if state.charge > 0 {
		state.firing = true
		state.taper = 1
	}
}
