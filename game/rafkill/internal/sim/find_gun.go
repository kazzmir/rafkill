package sim

import "math"

const findLockTicks = TicksPerSecond / 3

// A target twice as far away has about half the weight. The one-pixel
// floor keeps targets overlapping the player eligible without division by zero.
func (flight *Flight) pickFindTarget(candidates []*Enemy, used map[*Enemy]bool) *Enemy {
	weight := func(enemy *Enemy) float64 {
		delta := enemy.Pos.sub(flight.Player)
		return 1 / max(1, math.Hypot(delta.Horizontal, delta.Vertical))
	}
	total := 0.0
	for _, enemy := range candidates {
		if !used[enemy] {
			total += weight(enemy)
		}
	}
	roll := flight.rng.Float64() * total
	var chosen *Enemy
	for _, enemy := range candidates {
		if used[enemy] {
			continue
		}
		chosen = enemy
		roll -= weight(enemy)
		if roll < 0 {
			break
		}
	}
	return chosen
}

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
		flight.nextFindRefresh = 0
		return
	}
	if flight.Ticks >= flight.nextFindRefresh {
		clear(flight.findTargets[:])
		flight.nextFindRefresh = flight.Ticks + findLockTicks
	}
	flight.cooldown[index] = 1 + flight.rng.IntN(2)
	flight.event(ShotSound)
	origin := Point{math.Trunc(flight.Player.Horizontal), math.Trunc(flight.Player.Vertical)}
	var locks [5]*Enemy
	used := make(map[*Enemy]bool, len(locks))
	active := locks[:min(power+1, len(locks))]
	for slot := range active {
		for _, candidate := range candidates {
			if flight.findTargets[slot] != 0 && candidate.id == flight.findTargets[slot] && candidate.Pos.Horizontal >= 0 && candidate.Pos.Horizontal <= float64(flight.WorldWidth()) && candidate.Pos.Vertical >= 0 && candidate.Pos.Vertical <= Height {
				active[slot] = candidate
				used[candidate] = true
				break
			}
		}
	}
	for slot, target := range active {
		if target == nil {
			if len(used) == len(candidates) {
				clear(used)
			}
			target = flight.pickFindTarget(candidates, used)
			used[target] = true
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
