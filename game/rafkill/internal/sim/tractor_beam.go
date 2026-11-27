package sim

import "math"

// WeaponTractorBeam lays down a fresh row of stationary damage segments every
// tick. It locks onto an enemy, but does not pull or move it.
func (flight *Flight) fireTractorBeam(baseDamage, power int) {
	var first, target *Enemy
	for index := range flight.Enemies {
		enemy := &flight.Enemies[index]
		if enemy.HP <= 0 {
			continue
		}
		if first == nil {
			first = enemy
		}
		if flight.tractorTarget != 0 && enemy.id == flight.tractorTarget && enemy.Pos.Horizontal >= 0 && enemy.Pos.Horizontal <= float64(flight.WorldWidth()) && enemy.Pos.Vertical >= 0 && enemy.Pos.Vertical <= Height {
			target = enemy
			break
		}
	}
	if target == nil {
		target = first
	}
	if target == nil {
		flight.tractorTarget = 0
		return
	}
	flight.tractorTarget = flight.enemyID(target)
	origin := Point{math.Trunc(flight.Player.Horizontal), math.Trunc(flight.Player.Vertical)}
	center := Point{math.Trunc(target.Pos.Horizontal), math.Trunc(target.Pos.Vertical)}
	delta := center.sub(origin)
	length := int(math.Hypot(delta.Horizontal, delta.Vertical))
	heading := math.Trunc(.5 + math.Atan2(-delta.Vertical, delta.Horizontal)*180/math.Pi)
	direction := polar(-heading*math.Pi/180, 1)
	for offset := 0; offset < length; offset += 5 {
		position := origin.add(direction.scale(float64(offset)))
		flight.Bullets = append(flight.Bullets, Bullet{
			Pos:      Point{math.Trunc(position.Horizontal), math.Trunc(position.Vertical)},
			Friendly: true, Pattern: TractorBeam, Damage: baseDamage + power*2, Radius: 3,
			TractorHue: (power + 2) * 50 % 360,
		})
	}
}
