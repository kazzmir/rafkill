package sim

import "math"

const (
	chainLength     = 145
	chainHeadRadius = 22
	ChainFrames     = 13
)

type chainState struct {
	active         bool
	tip, velocity  Point
	stretch, frame int
}

// WeaponChainGun keeps the head in world coordinates. Ship movement stretches
// the tether and pulls the head back, building damage from its speed.
func (flight *Flight) fireChain() {
	state := &flight.chain
	anchor := Point{math.Trunc(flight.Player.Horizontal), math.Trunc(flight.Player.Vertical)}
	if !state.active {
		state.active = true
		state.tip = anchor.add(Point{3, 3})
	}
	state.frame = (state.frame + 1) % ChainFrames
	previous := Point{math.Trunc(state.tip.Horizontal), math.Trunc(state.tip.Vertical)}
	state.tip = state.tip.add(state.velocity)
	tip := Point{math.Trunc(state.tip.Horizontal), math.Trunc(state.tip.Vertical)}
	delta := anchor.sub(tip)
	distance := math.Hypot(delta.Horizontal, delta.Vertical)
	if distance < 2 {
		return
	}
	pull := delta.scale(1 / distance)
	if distance > chainLength {
		state.stretch = max(state.stretch, int(distance)-chainLength)
		state.velocity = state.velocity.add(pull.scale(float64(state.stretch) / 2))
		state.tip = anchor.sub(pull.scale(chainLength))
		tip = state.tip
	} else {
		state.stretch = 0
	}
	state.velocity = state.velocity.add(pull.scale(2))
	damage := int(math.Hypot(state.velocity.Horizontal, state.velocity.Vertical)) / 5
	travel := tip.sub(previous)
	length := math.Hypot(travel.Horizontal, travel.Vertical)
	// Invisible, one-tick samples fill the gaps when the head swings quickly.
	for offset := 0.0; offset < length; offset += 6 {
		sample := previous.add(travel.scale(offset / length))
		flight.Bullets = append(flight.Bullets, Bullet{Pos: sample, Friendly: true, Pattern: Chain, Damage: damage, Radius: chainHeadRadius})
	}
	flight.Bullets = append(flight.Bullets, Bullet{
		Pos: tip, Friendly: true, Pattern: Chain, Damage: damage, Radius: chainHeadRadius,
		ChainAnchor: anchor, ChainFrame: state.frame + 1,
	})
}
