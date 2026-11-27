package sim

import (
	"math"
	"math/rand/v2"
	"slices"
)

const Width, Height = 640, 480
const TicksPerSecond = 60
const WideFieldDifficulty = 3

type Point struct{ Horizontal, Vertical float64 }

func (point Point) add(other Point) Point {
	return Point{point.Horizontal + other.Horizontal, point.Vertical + other.Vertical}
}
func (point Point) sub(other Point) Point {
	return Point{point.Horizontal - other.Horizontal, point.Vertical - other.Vertical}
}
func (point Point) scale(factor float64) Point {
	return Point{point.Horizontal * factor, point.Vertical * factor}
}
func (point Point) unit() Point {
	if length := math.Hypot(point.Horizontal, point.Vertical); length != 0 {
		return point.scale(1 / length)
	}
	return point
}
func (point Point) angle() float64 { return math.Atan2(point.Vertical, point.Horizontal) }
func polar(angle, speed float64) Point {
	return Point{math.Cos(angle) * speed, math.Sin(angle) * speed}
}
func clamp(value, lower, upper float64) float64 { return min(upper, max(lower, value)) }
func touching(first, second Point, radius float64) bool {
	delta := first.sub(second)
	return delta.Horizontal*delta.Horizontal+delta.Vertical*delta.Vertical < radius*radius
}

type Input struct {
	MoveX, MoveY float64
	Fire, Switch bool
}
type Status int

const (
	Running Status = iota
	Cleared
	Destroyed
)

type Enemy struct {
	Pos                                Point
	Hull, HP, MaxHP, Group, Age, Flash int
	Boss, Meteor                       bool
	drift                              Point
	move, gun, fireAt                  int
	id                                 uint64
	velocity                           Point
}

type Bullet struct {
	Pos, Velocity                    Point
	Friendly                         bool
	Pattern, Damage, Age             int
	Radius                           float64
	MachineStrength                  int // projectile hull strength, independent of the equipped gun's power
	BeamLength, BeamAngle, BeamPower int
	TractorHue                       int
	LaserLife                        int
	laserContacts                    []uint64
	ChainFrame                       int // zero for invisible sweep samples, otherwise sprite index plus one
	ChainAnchor                      Point
	MassivePhase                     int
	TaurusShade, TaurusPower         int
	fragmentHits                     int
	trackerTarget                    uint64
	trackerHeading, trackerLife      int
	trackerLifetime                  int
	SwirlLifetime                    int
	trackerContacts                  []uint64
	stickyTarget                     uint64
	stickyOffset                     Point
	stickyFuse, blastFrame           int
	taurusPhase                      int
	taurusCenter                     Point
}

type DropKind int

const (
	Coin DropKind = iota
	Health
	Power
	Cloak
)

type Drop struct {
	Pos  Point
	Kind DropKind
	Age  int
}
type Burst struct {
	Pos    Point
	Age    int
	Large  bool
	Impact bool
}
type Event int

const (
	ShotSound Event = iota
	ExplodeSound
	PickupSound
	HealSound
	HitSound
	EnemyHitSound
	BossSound
	ShatterSound
	StickySound
)

type Flight struct {
	cameraLeft                                           float64
	Ship                                                 Ship
	Player                                               Point
	Bank                                                 int
	CloakTicks                                           int
	Ticks, Hit                                           int
	activeAccessory                                      int
	Status                                               Status
	Enemies                                              []Enemy
	Bullets                                              []Bullet
	Drops                                                []Drop
	Bursts                                               []Burst
	Events                                               []Event
	rng                                                  *rand.Rand
	rules                                                Rules
	cooldown                                             [WeaponCount]int
	machineAngle, radixAngle                             int
	beam                                                 beamState
	saber                                                saberState
	swirl                                                swirlState
	chain                                                chainState
	massive                                              massiveState
	nextEnemyID                                          uint64
	findTargets                                          [5]uint64
	tractorTarget                                        uint64
	nextFindRefresh                                      int
	groups                                               map[int]int // count of live members, including those still entering the screen
	nextGroup, bossAt, meteorFrom, meteorUntil, supplyAt int
	spawnedBoss                                          bool
	clearedAt                                            int
}

func NewFlight(ship Ship, rules Rules, seed uint64) *Flight {
	rng := rand.New(rand.NewPCG(seed, seed^0x92d68ca2))
	flight := &Flight{Ship: ship, Player: Point{0, Height - 55}, rng: rng, rules: rules, groups: make(map[int]int), bossAt: (7000 + ship.Difficulty*250) * 3 / 4, meteorFrom: 1500 + rng.IntN(900), meteorUntil: 2800 + rng.IntN(900), supplyAt: 400 + rng.IntN(150)}
	flight.Player.Horizontal = float64(flight.WorldWidth()) / 2
	flight.cameraLeft = float64(flight.WorldWidth()-Width) / 2
	return flight
}

func (flight *Flight) event(event Event) {
	if !slices.Contains(flight.Events, event) {
		flight.Events = append(flight.Events, event)
	}
}

var formations = [][]Point{
	{{0, 0}, {60, 0}}, {{0, 0}, {60, 0}, {120, 0}},
	{{0, 0}, {140, 0}, {70, 30}, {0, 60}, {140, 60}}, {{0, 0}, {40, 20}, {80, 40}, {120, 20}, {160, 0}},
	{{0, 0}, {0, -30}, {0, -60}}, {{0, 0}, {0, -30}, {0, -60}, {0, -90}, {0, -120}},
	{{0, 0}, {30, -25}, {60, -35}, {90, -25}, {120, 0}}, {{0, 0}, {100, 0}, {50, 40}},
	{{0, 0}, {100, 0}, {0, 40}, {100, 40}},
}

func (flight *Flight) spawnGroup() {
	pick := func(values []int) int { return values[flight.rng.IntN(len(values))] }
	formation := formations[flight.rng.IntN(len(formations))]
	origin := Point{float64(34 + flight.rng.IntN(flight.WorldWidth()-228)), float64(-110 - flight.rng.IntN(30))}
	hull, gun, move := pick(flight.rules.Hulls), pick(flight.rules.Guns), pick(flight.rules.Moves)
	drift := Point{flight.rng.Float64()*4 - 2, 1.35 + flight.rng.Float64()*1.2}
	level := flight.Ship.Stage
	hp := 8 + level*level*2 + (flight.Ship.Difficulty-1)*level*2
	flight.nextGroup++
	flight.groups[flight.nextGroup] = len(formation)
	for _, off := range formation {
		life := hp + flight.rng.IntN(hp/2+1)
		flight.Enemies = append(flight.Enemies, Enemy{Pos: origin.add(off), Hull: hull, HP: life, MaxHP: life, Group: flight.nextGroup, drift: drift, move: move, gun: gun, fireAt: 50 + flight.rng.IntN(90)})
	}
}

func (flight *Flight) spawn() {
	if flight.Ticks >= 100 && flight.Ticks < flight.bossAt-180 && (flight.Ticks-100)%120 == 0 {
		flight.spawnGroup()
		if flight.rng.IntN(6) < flight.Ship.Difficulty {
			flight.spawnGroup()
		}
	}
	if flight.Ticks >= flight.meteorFrom && flight.Ticks < flight.meteorUntil && flight.Ticks%95 == 0 {
		hp := 15 + flight.Ship.Stage*5
		flight.Enemies = append(flight.Enemies, Enemy{Pos: Point{float64(flight.rng.IntN(flight.WorldWidth())), -30}, HP: hp, MaxHP: hp, Meteor: true, drift: Point{flight.rng.Float64()*3 - 1.5, 2.4 + flight.rng.Float64()*2}})
	}
	if flight.Ticks == flight.supplyAt {
		flight.Drops = append(flight.Drops, Drop{Pos: Point{float64(80 + flight.rng.IntN(flight.WorldWidth()-160)), -20}, Kind: DropKind(1 + flight.rng.IntN(3))})
		if flight.supplyAt < flight.bossAt-600 {
			flight.supplyAt += 500 + flight.rng.IntN(500)
		}
	}
	if flight.Ticks == flight.bossAt {
		hp := 240 + flight.Ship.Stage*105 + flight.Ship.Difficulty*50
		flight.Enemies = append(flight.Enemies, Enemy{Pos: Point{float64(flight.WorldWidth()) / 2, -70}, HP: hp, MaxHP: hp, Boss: true, fireAt: 80})
		flight.spawnedBoss = true
		flight.event(BossSound)
	}
}

func (flight *Flight) Step(input Input) {
	if flight.Status != Running {
		return
	}
	flight.Ticks++
	flight.Events = flight.Events[:0]
	if flight.CloakTicks > 0 {
		flight.CloakTicks--
	}
	if flight.Hit > 0 {
		flight.Hit--
	}
	if input.Switch {
		previous := flight.Accessory()
		flight.cycleAccessory()
		if previous != flight.Accessory() {
			flight.saber = saberState{}
			flight.swirl = swirlState{}
			flight.chain = chainState{}
			flight.massive = massiveState{}
		}
	}
	flight.movePlayer(input)
	flight.spawn()
	flight.updateDrops()
	flight.playerFire(input.Fire)
	for index := range flight.Enemies {
		flight.moveEnemy(&flight.Enemies[index])
	}
	flight.updateBullets()
	flight.Enemies = slices.DeleteFunc(flight.Enemies, func(enemy Enemy) bool {
		if enemy.HP > 0 && enemy.Pos.Vertical > Height+75 {
			flight.leaveGroup(enemy, false)
			return true
		}
		if enemy.HP > 0 {
			return false
		}
		flight.leaveGroup(enemy, true)
		flight.Ship.Credits += enemy.MaxHP * 10
		flight.Bursts = append(flight.Bursts, Burst{Pos: enemy.Pos, Large: enemy.Boss})
		flight.event(ExplodeSound)
		if enemy.Boss {
			flight.Ship.Credits += 10000 * flight.Ship.Stage
			flight.clearedAt = flight.Ticks + 120
			flight.Bullets = slices.DeleteFunc(flight.Bullets, func(bullet Bullet) bool { return !bullet.Friendly })
		}
		return true
	})
	for index := range flight.Bursts {
		flight.Bursts[index].Age++
	}
	flight.Bursts = slices.DeleteFunc(flight.Bursts, func(burst Burst) bool { return burst.Expired() })
	if flight.Ship.Life <= 0 {
		flight.Status = Destroyed
	} else if flight.spawnedBoss && flight.clearedAt != 0 && flight.Ticks >= flight.clearedAt {
		flight.Status = Cleared
	}
}

func (flight *Flight) movePlayer(input Input) {
	velocity := Point{input.MoveX, input.MoveY}
	if math.Hypot(input.MoveX, input.MoveY) > 1 {
		velocity = velocity.unit()
	}
	flight.Player = flight.Player.add(velocity.scale(4.1))
	flight.Player.Horizontal = clamp(flight.Player.Horizontal, 20, float64(flight.WorldWidth()-20))
	flight.followPlayer()
	flight.Player.Vertical = clamp(flight.Player.Vertical, 36, Height-20)
	if input.MoveX == 0 {
		flight.Bank -= sign(flight.Bank)
	} else {
		flight.Bank = max(-4, min(4, flight.Bank+int(math.Copysign(1, input.MoveX))))
	}
}

func sign(value int) int {
	if value < 0 {
		return -1
	}
	if value > 0 {
		return 1
	}
	return 0
}

// Accessory returns the selected weapon's 1-based ID; zero means no accessory.
func (flight *Flight) Accessory() int {
	if id := flight.Ship.Accessories[flight.activeAccessory]; id != 0 {
		return id
	}
	for _, id := range flight.Ship.Accessories {
		if id != 0 {
			return id
		}
	}
	return 0
}

func (flight *Flight) cycleAccessory() {
	current := flight.Accessory()
	for slot, id := range flight.Ship.Accessories {
		if id != current {
			continue
		}
		for step := 1; step < len(flight.Ship.Accessories); step++ {
			next := (slot + step) % len(flight.Ship.Accessories)
			if flight.Ship.Accessories[next] != 0 {
				flight.activeAccessory = next
				return
			}
		}
		return
	}
}

func (flight *Flight) playerFire(fire bool) {
	flight.tickCooldowns()
	if !fire {
		flight.beam.resetBurst()
		if accessory := flight.Accessory(); accessory != 0 {
			flight.releaseWeapon(Weapons[accessory-1].Pattern)
		}
		return
	}
	var loadout [6]int
	copy(loadout[:], flight.Ship.Guns[:])
	loadout[5] = flight.Accessory()
	for _, id := range loadout {
		if id != 0 {
			flight.fireWeapon(id-1, flight.Ship.Power[id-1])
		}
	}
}

func (flight *Flight) tickCooldowns() {
	for index := range flight.cooldown {
		if flight.cooldown[index] > 0 {
			flight.cooldown[index]--
		}
	}
}

func (flight *Flight) fireWeapon(index, power int) {
	if flight.cooldown[index] > 0 {
		return
	}
	weapon := Weapons[index]
	if weapon.Pattern == FindGun {
		flight.fireFindGun(index, power)
		return
	}
	if weapon.Pattern == TractorBeam {
		flight.fireTractorBeam(weapon.Damage, power)
		return
	}
	if weapon.Pattern == MassiveOrb {
		flight.chargeMassive()
		return
	}
	if weapon.Pattern == Chain {
		flight.fireChain()
		return
	}
	if weapon.Pattern == SwirlWave {
		flight.chargeSwirl()
		return
	}
	if weapon.Pattern == Saber {
		flight.stepSaber(true)
		return
	}
	if weapon.Pattern == Beam {
		flight.fireBeam(index, power, weapon)
		return
	}
	switch weapon.Pattern {
	case Radix, Spread, Taurus, MiniMissile, Shatter, Yehat, Arc, StickyBomb, Rocket, SmallPulse, Tracker, Laser:
		flight.cooldown[index] = weapon.Delay
		flight.event(ShotSound)
		switch weapon.Pattern {
		case Radix:
			flight.fireRadix(power)
		case Spread:
			flight.fireSpread(power, weapon.Damage)
		case Taurus:
			flight.fireTaurus(power, weapon.Damage*(power+1))
		case MiniMissile:
			if power >= 3 {
				flight.cooldown[index] -= 2
			}
			flight.fireMiniMissile(power, weapon.Damage)
		case Shatter:
			flight.fireShatter(weapon.Damage + power*2)
		case Yehat:
			flight.fireYehat(weapon.Damage + power*6)
		case Arc:
			flight.fireArc(weapon.Damage + power*2)
		case StickyBomb:
			flight.cooldown[index] -= power * 3
			flight.fireStickyBomb(weapon.Damage + power*3)
		case Rocket:
			if power >= 2 {
				flight.cooldown[index] -= 2
			}
			flight.fireRockets(power, weapon.Damage)
		case SmallPulse:
			flight.cooldown[index] = pulseIntervals[power]
			flight.firePulse(power)
		case Tracker:
			flight.fireTracker(power, weapon.Damage)
		case Laser:
			flight.fireLaser(power, weapon.Damage)
		}
		return
	}
	flight.cooldown[index] = max(5, weapon.Delay-power)
	flight.event(ShotSound)
	if weapon.Pattern == Machine {
		flight.fireMachineGun(power, weapon.Damage*(4+power)/4)
		return
	}
	offsets := []float64{0}
	speed, radius := 9.0, 4.0
	switch weapon.Pattern {
	case Pulse:
		speed = 7
		radius = 12
	}
	for _, off := range offsets {
		flight.Bullets = append(flight.Bullets, Bullet{Pos: Point{flight.Player.Horizontal + off*24, flight.Player.Vertical - 17}, Velocity: polar(-math.Pi/2+off, speed), Friendly: true, Pattern: weapon.Pattern, Damage: weapon.Damage * (4 + power) / 4, Radius: radius})
	}
}

func (flight *Flight) moveEnemy(enemy *Enemy) {
	previous := enemy.Pos
	enemy.Age++
	if enemy.Flash > 0 {
		enemy.Flash--
	}
	age := float64(enemy.Age)
	if enemy.Boss {
		enemy.Pos.Vertical = min(110, enemy.Pos.Vertical+1.75)
		enemy.Pos.Horizontal = float64(flight.WorldWidth())/2 + math.Sin(age/93)*155
	} else {
		velocity := enemy.drift
		switch enemy.move {
		case 1:
			velocity.Horizontal = math.Copysign(2.8, enemy.drift.Horizontal)
			velocity.Vertical *= .7
		case 2:
			velocity.Horizontal = 0
			velocity.Vertical *= .7
		case 3:
			velocity.Horizontal = math.Copysign(2.1, enemy.drift.Horizontal) * math.Sin(age/21)
		case 4:
			velocity.Horizontal = 2.85 * math.Sin(age/55)
		case 5:
			velocity.Horizontal = -2.85 * math.Sin(age/55)
		case 6:
			velocity.Horizontal = 3.5 * math.Cos(age/23)
		case 7:
			velocity.Vertical += 1.1 * math.Cos(age/28)
		case 8:
			velocity.Horizontal = clamp((flight.Player.Horizontal-enemy.Pos.Horizontal)/72, -2, 2) + math.Sin(age/27)
		}
		enemy.Pos = enemy.Pos.add(velocity)
		if !enemy.Meteor && (enemy.Pos.Horizontal < 22 || enemy.Pos.Horizontal > float64(flight.WorldWidth()-22)) {
			enemy.drift.Horizontal = -enemy.drift.Horizontal
			enemy.Pos.Horizontal = clamp(enemy.Pos.Horizontal, 22, float64(flight.WorldWidth()-22))
		}
	}
	enemy.velocity = enemy.Pos.sub(previous)
	if !enemy.Meteor && enemy.Pos.Vertical > 10 && enemy.Pos.Vertical < Height-20 && enemy.Age >= enemy.fireAt && flight.clearedAt == 0 {
		flight.enemyFire(enemy)
	}
	if flight.CloakTicks == 0 && enemy.HP > 0 && enemyHit(enemy, flight.Player, 9) {
		flight.damage(18)
		if !enemy.Boss {
			enemy.HP = 0
		}
	}
}

func (flight *Flight) enemyFire(enemy *Enemy) {
	aim := flight.Player.sub(enemy.Pos).angle()
	emit := func(offsetX, angle, speed, radius float64, pattern int) {
		flight.Bullets = append(flight.Bullets, Bullet{Pos: Point{enemy.Pos.Horizontal + offsetX, enemy.Pos.Vertical + 10}, Velocity: polar(angle, speed), Damage: 6 + flight.Ship.Difficulty, Radius: radius, Pattern: pattern})
	}
	down, speed := math.Pi/2, 2.65+float64(flight.Ship.Difficulty)*.18
	enemy.fireAt = enemy.Age + 82 + flight.rng.IntN(64) - 5*flight.Ship.Difficulty
	if enemy.Boss {
		for spread := -3; spread <= 3; spread++ {
			emit(float64(spread*12), aim+float64(spread)*.22, speed+0.4, 5, Swirl)
		}
		enemy.fireAt = enemy.Age + max(23, 64-4*flight.Ship.Stage-3*flight.Ship.Difficulty)
		return
	}
	switch enemy.gun {
	case 0:
		emit(0, down, speed, 3, Machine)
	case 1:
		emit(0, down, speed, 6, Pulse)
	case 2, 3:
		offset := float64((enemy.gun - 1) * 9)
		emit(-offset, down, speed, 3, Machine)
		emit(offset, down, speed, 3, Machine)
	case 4, 6, 7, 8:
		radius := 3.0
		if enemy.gun == 7 {
			radius = 6
		}
		emit(0, aim, speed, radius, Machine)
		if enemy.gun == 6 || enemy.gun == 8 {
			enemy.fireAt -= 36
		}
	case 5:
		for spread := -1; spread <= 1; spread++ {
			emit(0, down+float64(spread)*.2, speed, 4, Pulse)
		}
	case 9:
		emit(0, down, speed, 5, Missile)
	case 10:
		emit(-10, .42, speed, 4, Spread)
		emit(10, math.Pi-.42, speed, 4, Spread)
	case 11:
		emit(0, down, speed, 5, Swirl)
	case 12, 13:
		emit(0, aim, speed, 5, Swirl)
		if enemy.gun == 13 {
			enemy.fireAt -= 30
		}
	case 14:
		emit(-8, aim-.18, speed, 4, Swirl)
		emit(8, aim+.18, speed, 4, Swirl)
	}
}

func hitRadii(enemy *Enemy) Point {
	if enemy.Boss {
		return Point{86, 47}
	}
	if enemy.Meteor {
		return Point{16, 16}
	}
	return enemyRadii[enemy.Hull]
}

func enemyHit(enemy *Enemy, point Point, radius float64) bool {
	radii := hitRadii(enemy)
	ratioX, ratioY := (point.Horizontal-enemy.Pos.Horizontal)/(radii.Horizontal+radius), (point.Vertical-enemy.Pos.Vertical)/(radii.Vertical+radius)
	return ratioX*ratioX+ratioY*ratioY < 1
}

// Approximate the opaque area of each original enemy sprite, excluding thin wings.
var enemyRadii = [10]Point{
	{20, 25}, {29, 13}, {18, 30}, {19, 22}, {11, 9},
	{12, 20}, {24, 27}, {14, 14}, {26, 22}, {37, 25},
}

func (flight *Flight) hitEnemy(enemy *Enemy, damage int) {
	enemy.HP -= damage
	enemy.Flash = 4
	if damage > 0 {
		flight.event(EnemyHitSound)
	}
}

func (flight *Flight) damage(damage int) {
	if flight.Hit != 0 || flight.CloakTicks > 0 {
		return
	}
	flight.Hit = 23
	flight.event(HitSound)
	shield := min(flight.Ship.Shield, damage)
	flight.Ship.Shield -= shield
	flight.Ship.Life = max(0, flight.Ship.Life-(damage-shield))
	if flight.Ship.Life == 0 {
		flight.Bursts = append(flight.Bursts, Burst{Pos: flight.Player, Large: true})
		flight.event(ExplodeSound)
	}
}

func (flight *Flight) updateBullets() {
	flight.Bullets = slices.DeleteFunc(flight.Bullets, func(bullet Bullet) bool {
		if bullet.Pattern == Tracker {
			return bullet.Age >= bullet.trackerLifetime
		}
		return bullet.Age >= 230
	})
	keep := flight.Bullets[:0]
	// Add impact fragments after iterating so they cannot overwrite unread bullets.
	var fragments []Bullet
	for _, bullet := range flight.Bullets {
		if bullet.Pattern == StickyBomb || bullet.Pattern == StickyBlast {
			if flight.stepSticky(&bullet) {
				keep = append(keep, bullet)
			}
			continue
		}
		if (bullet.Pattern == TractorBeam || bullet.Pattern == Chain || bullet.Pattern == MassiveOrbit) && bullet.Age != 0 {
			continue
		}
		if bullet.Pattern == Beam || bullet.Pattern == Saber {
			if bullet.Age == 0 {
				flight.hitWithBeam(bullet)
				bullet.Age++
				keep = append(keep, bullet)
			}
			continue
		}
		bullet.Age++
		if bullet.Pattern == SwirlWave {
			if !bullet.dissipateSwirl() {
				continue
			}
		}
		if bullet.Pattern == Tracker {
			flight.steerTracker(&bullet)
		} else if !bullet.Friendly && bullet.Pattern == Missile {
			bullet.Velocity = bullet.Velocity.scale(.992).add(flight.Player.sub(bullet.Pos).unit().scale(.026))
		}
		if bullet.Pattern == NovaPulse {
			bullet.Velocity.Vertical -= .20
		}
		if bullet.Pattern == Taurus {
			bullet.moveTaurus()
		} else {
			bullet.Pos = bullet.Pos.add(bullet.Velocity)
		}
		if bullet.Pattern == Swirl {
			bullet.Pos.Horizontal += math.Cos(float64(bullet.Age)*.24) * 2
		}
		if bullet.Pos.Horizontal < -25 || bullet.Pos.Horizontal > float64(flight.WorldWidth()+25) || bullet.Pos.Vertical < -25 || bullet.Pos.Vertical > Height+25 {
			continue
		}
		hit := false
		if bullet.Friendly {
			for index := range flight.Enemies {
				enemy := &flight.Enemies[index]
				if enemy.HP > 0 && projectileHits(enemy, bullet) {
					if bullet.Pattern == Tracker && !flight.trackerContact(&bullet, enemy) {
						continue
					}
					if bullet.Pattern == Laser && !flight.laserContact(&bullet, enemy) {
						continue
					}
					flight.hitEnemy(enemy, bullet.Damage)
					if bullet.Pattern == Laser {
						flight.Bursts = append(flight.Bursts, Burst{Pos: bullet.Pos, Impact: true})
						if bullet.LaserLife > 0 {
							continue
						}
						hit = true
						break
					}
					if bullet.Pattern == Yehat {
						pushYehatTarget(enemy, bullet.Pos)
					}
					if bullet.Pattern == MassiveOrb {
						continue
					}
					if bullet.isPlayerPulse() || bullet.Pattern == Tracker {
						flight.Bursts = append(flight.Bursts, Burst{Pos: bullet.Pos, Impact: true})
						if bullet.Pattern != Tracker || bullet.trackerLife > 0 {
							continue
						}
					}
					hit = true
					break
				}
			}
		} else if flight.CloakTicks == 0 && touching(bullet.Pos, flight.Player, bullet.Radius+7) {
			flight.damage(bullet.Damage)
			hit = true
		}
		if hit {
			switch bullet.Pattern {
			case Shatter:
				fragments = flight.shatter(fragments, bullet)
			case ShatterFragment:
				bullet.fragmentHits--
				hit = bullet.fragmentHits == 0
			}
		}
		if !hit || bullet.Pattern == TractorBeam || bullet.Pattern == Chain || bullet.Pattern == MassiveOrbit {
			keep = append(keep, bullet)
		}
	}
	flight.Bullets = append(keep, fragments...)
}

func (flight *Flight) leaveGroup(enemy Enemy, killed bool) {
	remaining := flight.groups[enemy.Group]
	if remaining == 0 {
		return
	}
	if !killed {
		delete(flight.groups, enemy.Group)
		return
	}
	if remaining > 1 {
		flight.groups[enemy.Group] = remaining - 1
		return
	}
	delete(flight.groups, enemy.Group)
	kind := Coin
	if flight.rng.IntN(5) == 0 {
		kind = DropKind(1 + flight.rng.IntN(3))
	}
	flight.Drops = append(flight.Drops, Drop{Pos: enemy.Pos, Kind: kind})
}

func (flight *Flight) updateDrops() {
	keep := flight.Drops[:0]
	for _, drop := range flight.Drops {
		drop.Age++
		drop.Pos.Vertical += 1.7
		if drop.Pos.Vertical > Height+26 {
			continue
		}
		if touching(drop.Pos, flight.Player, 24) {
			switch drop.Kind {
			case Coin:
				flight.Ship.Credits += 1200 + flight.Ship.Stage*300
				flight.event(PickupSound)
			case Health:
				flight.Ship.Life = min(flight.Ship.MaxLife(), flight.Ship.Life+20)
				flight.event(HealSound)
			case Power:
				flight.upgradePrimaryGun()
				flight.event(PickupSound)
			case Cloak:
				flight.CloakTicks = 5 * TicksPerSecond
				flight.event(PickupSound)
			}
			continue
		}
		keep = append(keep, drop)
	}
	flight.Drops = keep
}
