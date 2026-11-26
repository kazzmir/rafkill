package sim

import "math"

func (flight *Flight) enemyID(enemy *Enemy) uint64 {
	if enemy.id == 0 {
		flight.nextEnemyID++
		enemy.id = flight.nextEnemyID
	}
	return enemy.id
}

// WeaponFindGun locks onto enemies by slot, leads their motion at launch,
// and fires ordinary machine-gun pellets that do not steer afterward.
func (flight *Flight) fireFindGun(index, power int) {
	var candidates []*Enemy
	for enemyIndex := range flight.Enemies {
		enemy := &flight.Enemies[enemyIndex]
		if enemy.HP > 0 {
			candidates = append(candidates, enemy)
		}
	}
	if len(candidates) == 0 {
		clear(flight.findTargets[:])
		return
	}
	flight.cooldown[index] = 1 + flight.rng.IntN(2)
	flight.event(ShotSound)
	origin := Point{math.Trunc(flight.Player.Horizontal), math.Trunc(flight.Player.Vertical)}
	next := 0
	for slot := 0; slot <= min(power, 4); slot++ {
		var target *Enemy
		for _, candidate := range candidates {
			if flight.findTargets[slot] != 0 && candidate.id == flight.findTargets[slot] && candidate.Pos.Horizontal >= 0 && candidate.Pos.Horizontal <= Width && candidate.Pos.Vertical >= 0 && candidate.Pos.Vertical <= Height {
				target = candidate
				break
			}
		}
		if target == nil {
			target = candidates[next]
			next = (next + 1) % len(candidates)
			flight.findTargets[slot] = flight.enemyID(target)
		}
		center := Point{math.Trunc(target.Pos.Horizontal), math.Trunc(target.Pos.Vertical)}
		distance := math.Trunc(math.Hypot(center.Horizontal-origin.Horizontal, center.Vertical-origin.Vertical))
		predicted := center.add(target.velocity.scale(math.Sqrt(distance) * 2 / 3))
		delta := Point{math.Trunc(predicted.Horizontal) - origin.Horizontal, math.Trunc(predicted.Vertical) - origin.Vertical}
		heading := math.Trunc(.5 + math.Atan2(-delta.Vertical, delta.Horizontal)*180/math.Pi)
		if delta.Vertical == 0 && delta.Horizontal <= 0 {
			heading = 180
		}
		strength := power/3 + slot + 1
		flight.Bullets = append(flight.Bullets, Bullet{
			Pos: origin, Velocity: polar(-heading*math.Pi/180, 18), Friendly: true, Pattern: FindGun,
			Damage: strength, Radius: 1, MachineStrength: strength,
		})
	}
}
