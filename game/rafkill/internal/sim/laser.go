package sim

import (
	"math"
	"slices"
)

var laserVolleys = [...][]struct {
	offset float64
	heavy  bool
}{
	{{0, false}},
	{{-12, false}, {12, false}},
	{{-24, false}, {24, false}, {-9, false}, {9, false}},
	{{0, true}, {-16, false}, {16, false}},
	{{0, true}, {-16, true}, {16, true}},
}

func (bullet Bullet) LaserLength() int { return max(1, bullet.LaserLife*3/2) }

// WeaponLaser chooses a target independently for each muzzle, then the shot
// travels straight. Only enemies inside the narrow forward cone are eligible.
func (flight *Flight) fireLaser(power, damage int) {
	for _, shot := range laserVolleys[power] {
		origin := Point{math.Trunc(flight.Player.Horizontal) + shot.offset, math.Trunc(flight.Player.Vertical)}
		velocity := Point{Vertical: -22}
		eligible := 0
		for _, enemy := range flight.Enemies {
			if enemy.HP <= 0 {
				continue
			}
			delta := Point{math.Trunc(enemy.Pos.Horizontal) - origin.Horizontal, math.Trunc(enemy.Pos.Vertical) - origin.Vertical}
			heading := math.Trunc(.5 + math.Atan2(-delta.Vertical, delta.Horizontal)*180/math.Pi)
			if heading <= 75 || heading >= 105 {
				continue
			}
			eligible++
			if flight.rng.IntN(eligible) == 0 {
				velocity = polar(-heading*math.Pi/180, 22)
			}
		}
		strength := damage
		if shot.heavy {
			strength *= 2
		}
		flight.Bullets = append(flight.Bullets, Bullet{
			Pos: origin, Velocity: velocity, Friendly: true, Pattern: Laser, Damage: strength, Radius: 4, LaserLife: 21,
		})
	}
}

func (flight *Flight) laserContact(bullet *Bullet, enemy *Enemy) bool {
	id := flight.enemyID(enemy)
	if slices.Contains(bullet.laserContacts, id) {
		return false
	}
	bullet.laserContacts = append(bullet.laserContacts, id)
	bullet.LaserLife -= 2
	return true
}
