package sim

import "math"

const (
	stickyFuseTicks   = 30
	stickyBlastFrames = 20
	stickyGrowth      = 6
)

// WeaponStick fires one animated bomb; its strength only matters after the fuse.
func (flight *Flight) fireStickyBomb(strength int) {
	flight.Bullets = append(flight.Bullets, Bullet{
		Pos:      Point{math.Trunc(flight.Player.Horizontal), math.Trunc(flight.Player.Vertical)},
		Velocity: Point{Vertical: -1.4 * 8}, Friendly: true, Pattern: StickyBomb, Damage: strength, Radius: 20,
	})
}

func (flight *Flight) stepSticky(bomb *Bullet) bool {
	bomb.Age++
	if bomb.Pattern == StickyBomb {
		if bomb.stickyTarget == 0 {
			bomb.Pos = bomb.Pos.add(bomb.Velocity)
			if bomb.Pos.Vertical < -25 {
				return false
			}
			for index := range flight.Enemies {
				target := &flight.Enemies[index]
				if target.HP <= 0 || !enemyHit(target, bomb.Pos, bomb.Radius) {
					continue
				}
				if target.stickyID == 0 {
					flight.nextStickyID++
					target.stickyID = flight.nextStickyID
				}
				bomb.stickyTarget = target.stickyID
				bomb.stickyOffset = bomb.Pos.sub(target.Pos)
				bomb.stickyFuse = stickyFuseTicks
				bomb.Velocity = Point{}
				break
			}
			return true
		}
		// Use an ID rather than a pointer or slice index: the enemy slice compacts
		// after kills and grows when new waves enter.
		attached := false
		for index := range flight.Enemies {
			target := &flight.Enemies[index]
			if target.stickyID == bomb.stickyTarget && target.HP > 0 {
				bomb.Pos = target.Pos.add(bomb.stickyOffset)
				attached = true
				break
			}
		}
		bomb.stickyFuse--
		if attached && bomb.stickyFuse > 0 {
			return true
		}
		bomb.Pattern = StickyBlast
		flight.event(StickySound)
	}
	if bomb.blastFrame >= stickyBlastFrames {
		return false
	}
	bomb.blastFrame++
	// Explode_WHull's visible radius is three pixels larger than its hit area.
	hitRadius := float64(bomb.blastFrame * stickyGrowth)
	bomb.Radius = hitRadius + 3
	for index := range flight.Enemies {
		target := &flight.Enemies[index]
		if target.HP > 0 && enemyHit(target, bomb.Pos, hitRadius) {
			target.HP -= bomb.Damage
			target.Flash = 4
		}
	}
	return true
}
