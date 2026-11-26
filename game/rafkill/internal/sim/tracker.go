package sim

import (
	"math"
	"slices"
)

const trackerSpeed = 2.1

// WeaponFollow starts each projectile facing up. Power adds more projectiles
// and hull life, but does not increase the contact damage of each orb.
func (flight *Flight) fireTracker(power, damage int) {
	origin := Point{math.Trunc(flight.Player.Horizontal), math.Trunc(flight.Player.Vertical)}
	for range power + 1 {
		flight.Bullets = append(flight.Bullets, Bullet{
			Pos: origin, Friendly: true, Pattern: Tracker, Damage: damage, Radius: 3,
			trackerHeading: 90, trackerLife: 10 + power*8,
			trackerLifetime: (5 + power) * TicksPerSecond,
		})
	}
}

func (flight *Flight) steerTracker(bullet *Bullet) {
	var target *Enemy
	for index := range flight.Enemies {
		enemy := &flight.Enemies[index]
		if enemy.HP > 0 && bullet.trackerTarget != 0 && enemy.id == bullet.trackerTarget {
			target = enemy
			break
		}
	}
	if target == nil {
		// Reservoir sampling gives each live enemy an equal chance at a new lock.
		eligible := 0
		for index := range flight.Enemies {
			enemy := &flight.Enemies[index]
			if enemy.HP > 0 {
				eligible++
				if flight.rng.IntN(eligible) == 0 {
					target = enemy
				}
			}
		}
		bullet.trackerTarget = 0
		if target != nil {
			bullet.trackerTarget = flight.enemyID(target)
		}
	}
	if target != nil && flight.rng.IntN(3) != 0 {
		delta := target.Pos.sub(bullet.Pos)
		aim := int(math.Trunc(.5 + math.Atan2(-delta.Vertical, delta.Horizontal)*180/math.Pi))
		aim = (aim + 360) % 360
		// Follow::MoveReal turns by two one-degree steps along the shorter arc.
		for range 2 {
			difference := aim - bullet.trackerHeading
			if difference > 180 || (difference <= 0 && difference >= -180) {
				bullet.trackerHeading = (bullet.trackerHeading + 359) % 360
			} else {
				bullet.trackerHeading = (bullet.trackerHeading + 1) % 360
			}
		}
	}
	bullet.Velocity = polar(-float64(bullet.trackerHeading)*math.Pi/180, trackerSpeed)
}

func (flight *Flight) trackerContact(bullet *Bullet, enemy *Enemy) bool {
	id := flight.enemyID(enemy)
	if slices.Contains(bullet.trackerContacts, id) {
		return false
	}
	bullet.trackerContacts = append(bullet.trackerContacts, id)
	const enemyContactDamage = 4 // SHIP_DAMAGE in the original
	if !enemy.Meteor {
		bullet.trackerLife -= enemyContactDamage
	}
	return true
}
