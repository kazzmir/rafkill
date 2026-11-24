package sim

import (
	"math"
	"math/rand/v2"
	"slices"
)

const Width, Height = 640, 480

type Point struct{ X, Y float64 }

func (a Point) add(b Point) Point     { return Point{a.X + b.X, a.Y + b.Y} }
func (a Point) sub(b Point) Point     { return Point{a.X - b.X, a.Y - b.Y} }
func (a Point) scale(s float64) Point { return Point{a.X * s, a.Y * s} }
func (a Point) unit() Point {
	if len := math.Hypot(a.X, a.Y); len != 0 {
		return a.scale(1 / len)
	}
	return a
}
func (a Point) angle() float64 { return math.Atan2(a.Y, a.X) }
func polar(angle, speed float64) Point {
	return Point{math.Cos(angle) * speed, math.Sin(angle) * speed}
}
func clamp(x, lo, hi float64) float64     { return min(hi, max(lo, x)) }
func touching(a, b Point, r float64) bool { d := a.sub(b); return d.X*d.X+d.Y*d.Y < r*r }

type Input struct {
	X, Y         float64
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
}

type Bullet struct {
	Pos, Velocity        Point
	Friendly             bool
	Pattern, Damage, Age int
	Radius               float64
}

type DropKind int

const (
	Coin DropKind = iota
	Health
	Power
	WeaponUp
)

type Drop struct {
	Pos  Point
	Kind DropKind
	Age  int
}
type Burst struct {
	Pos   Point
	Age   int
	Large bool
}
type Event int

const (
	ShotSound Event = iota
	ExplodeSound
	PickupSound
	HealSound
	HitSound
	BossSound
)

type Flight struct {
	Ship                                                 Ship
	Player                                               Point
	Bank                                                 int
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
	groups                                               map[int]int // count of live members, including those still entering the screen
	nextGroup, bossAt, meteorFrom, meteorUntil, supplyAt int
	spawnedBoss                                          bool
	clearedAt                                            int
}

func NewFlight(ship Ship, rules Rules, seed uint64) *Flight {
	rng := rand.New(rand.NewPCG(seed, seed^0x92d68ca2))
	return &Flight{Ship: ship, Player: Point{Width / 2, Height - 55}, rng: rng, rules: rules, groups: make(map[int]int), bossAt: (7000 + ship.Difficulty*250) * 3 / 4, meteorFrom: 1500 + rng.IntN(900), meteorUntil: 2800 + rng.IntN(900), supplyAt: 400 + rng.IntN(150)}
}

func (f *Flight) event(e Event) {
	if !slices.Contains(f.Events, e) {
		f.Events = append(f.Events, e)
	}
}

var formations = [][]Point{
	{{0, 0}, {60, 0}}, {{0, 0}, {60, 0}, {120, 0}},
	{{0, 0}, {140, 0}, {70, 30}, {0, 60}, {140, 60}}, {{0, 0}, {40, 20}, {80, 40}, {120, 20}, {160, 0}},
	{{0, 0}, {0, -30}, {0, -60}}, {{0, 0}, {0, -30}, {0, -60}, {0, -90}, {0, -120}},
	{{0, 0}, {30, -25}, {60, -35}, {90, -25}, {120, 0}}, {{0, 0}, {100, 0}, {50, 40}},
	{{0, 0}, {100, 0}, {0, 40}, {100, 40}},
}

func (f *Flight) spawnGroup() {
	pick := func(values []int) int { return values[f.rng.IntN(len(values))] }
	formation := formations[f.rng.IntN(len(formations))]
	origin := Point{float64(34 + f.rng.IntN(Width-228)), float64(-110 - f.rng.IntN(30))}
	hull, gun, move := pick(f.rules.Hulls), pick(f.rules.Guns), pick(f.rules.Moves)
	drift := Point{f.rng.Float64()*4 - 2, 1.35 + f.rng.Float64()*1.2}
	level := f.Ship.Stage
	hp := 8 + level*level*2 + (f.Ship.Difficulty-1)*level*2
	f.nextGroup++
	f.groups[f.nextGroup] = len(formation)
	for _, off := range formation {
		life := hp + f.rng.IntN(hp/2+1)
		f.Enemies = append(f.Enemies, Enemy{Pos: origin.add(off), Hull: hull, HP: life, MaxHP: life, Group: f.nextGroup, drift: drift, move: move, gun: gun, fireAt: 50 + f.rng.IntN(90)})
	}
}

func (f *Flight) spawn() {
	if f.Ticks >= 100 && f.Ticks < f.bossAt-180 && (f.Ticks-100)%120 == 0 {
		f.spawnGroup()
		if f.rng.IntN(6) < f.Ship.Difficulty {
			f.spawnGroup()
		}
	}
	if f.Ticks >= f.meteorFrom && f.Ticks < f.meteorUntil && f.Ticks%95 == 0 {
		hp := 15 + f.Ship.Stage*5
		f.Enemies = append(f.Enemies, Enemy{Pos: Point{float64(f.rng.IntN(Width)), -30}, HP: hp, MaxHP: hp, Meteor: true, drift: Point{f.rng.Float64()*3 - 1.5, 2.4 + f.rng.Float64()*2}})
	}
	if f.Ticks == f.supplyAt {
		f.Drops = append(f.Drops, Drop{Pos: Point{float64(80 + f.rng.IntN(Width-160)), -20}, Kind: DropKind(1 + f.rng.IntN(3))})
		if f.supplyAt < f.bossAt-600 {
			f.supplyAt += 500 + f.rng.IntN(500)
		}
	}
	if f.Ticks == f.bossAt {
		hp := 240 + f.Ship.Stage*105 + f.Ship.Difficulty*50
		f.Enemies = append(f.Enemies, Enemy{Pos: Point{Width / 2, -70}, HP: hp, MaxHP: hp, Boss: true, fireAt: 80})
		f.spawnedBoss = true
		f.event(BossSound)
	}
}

func (f *Flight) Step(input Input) {
	if f.Status != Running {
		return
	}
	f.Ticks++
	f.Events = f.Events[:0]
	if f.Hit > 0 {
		f.Hit--
	}
	if input.Switch {
		f.cycleAccessory()
	}
	velocity := Point{input.X, input.Y}
	if math.Hypot(input.X, input.Y) > 1 {
		velocity = velocity.unit()
	}
	f.Player = f.Player.add(velocity.scale(4.1))
	f.Player.X = clamp(f.Player.X, 20, Width-20)
	f.Player.Y = clamp(f.Player.Y, 36, Height-20)
	if input.X == 0 {
		f.Bank -= sign(f.Bank)
	} else {
		f.Bank = max(-4, min(4, f.Bank+int(math.Copysign(1, input.X))))
	}
	f.spawn()
	f.playerFire(input.Fire)
	for i := range f.Enemies {
		f.moveEnemy(&f.Enemies[i])
	}
	f.updateBullets()
	f.Enemies = slices.DeleteFunc(f.Enemies, func(e Enemy) bool {
		if e.HP > 0 && e.Pos.Y > Height+75 {
			f.leaveGroup(e, false)
			return true
		}
		if e.HP > 0 {
			return false
		}
		f.leaveGroup(e, true)
		f.Ship.Credits += e.MaxHP * 10
		f.Bursts = append(f.Bursts, Burst{Pos: e.Pos, Large: e.Boss})
		f.event(ExplodeSound)
		if e.Boss {
			f.Ship.Credits += 10000 * f.Ship.Stage
			f.clearedAt = f.Ticks + 120
			f.Bullets = slices.DeleteFunc(f.Bullets, func(b Bullet) bool { return !b.Friendly })
		}
		return true
	})
	for i := range f.Bursts {
		f.Bursts[i].Age++
	}
	f.Bursts = slices.DeleteFunc(f.Bursts, func(b Burst) bool { return b.Age >= 60 })
	f.updateDrops()
	if f.Ship.Life <= 0 {
		f.Status = Destroyed
	} else if f.spawnedBoss && f.clearedAt != 0 && f.Ticks >= f.clearedAt {
		f.Status = Cleared
	}
}

func sign(x int) int {
	if x < 0 {
		return -1
	}
	if x > 0 {
		return 1
	}
	return 0
}

// Accessory returns the selected weapon's 1-based ID; zero means no accessory.
func (f *Flight) Accessory() int {
	if id := f.Ship.Accessories[f.activeAccessory]; id != 0 {
		return id
	}
	for _, id := range f.Ship.Accessories {
		if id != 0 {
			return id
		}
	}
	return 0
}

func (f *Flight) cycleAccessory() {
	current := f.Accessory()
	for i, id := range f.Ship.Accessories {
		if id != current {
			continue
		}
		for step := 1; step < len(f.Ship.Accessories); step++ {
			next := (i + step) % len(f.Ship.Accessories)
			if f.Ship.Accessories[next] != 0 {
				f.activeAccessory = next
				return
			}
		}
		return
	}
}

func (f *Flight) playerFire(fire bool) {
	for i := range f.cooldown {
		if f.cooldown[i] > 0 {
			f.cooldown[i]--
		}
	}
	if !fire {
		return
	}
	var loadout [6]int
	copy(loadout[:], f.Ship.Guns[:])
	loadout[5] = f.Accessory()
	for _, id := range loadout {
		if id == 0 || f.cooldown[id-1] > 0 {
			continue
		}
		w, power := Weapons[id-1], f.Ship.Power[id-1]
		f.cooldown[id-1] = max(5, w.Delay-power)
		f.event(ShotSound)
		offsets := []float64{0}
		speed, radius := 9.0, 4.0
		switch w.Pattern {
		case Machine:
			offsets = []float64{-.035, .035}
			speed = 10
		case Spread:
			offsets = []float64{-.24, 0, .24}
		case Arc:
			offsets = []float64{-.48, .48}
			speed = 8
		case Swirl:
			offsets = []float64{-.17, 0, .17}
			speed = 7
		case Chain:
			offsets = []float64{-.11, .11}
			radius = 7
		case Beam:
			speed = 15
			radius = 6
		case Seeker, Missile:
			speed = 6
			radius = 6
		case Pulse, Saber:
			speed = 7
			radius = 12
		}
		for _, off := range offsets {
			f.Bullets = append(f.Bullets, Bullet{Pos: Point{f.Player.X + off*24, f.Player.Y - 17}, Velocity: polar(-math.Pi/2+off, speed), Friendly: true, Pattern: w.Pattern, Damage: w.Damage * (4 + power) / 4, Radius: radius})
		}
	}
}

func (f *Flight) moveEnemy(e *Enemy) {
	e.Age++
	if e.Flash > 0 {
		e.Flash--
	}
	age := float64(e.Age)
	if e.Boss {
		e.Pos.Y = min(110, e.Pos.Y+1.75)
		e.Pos.X = Width/2 + math.Sin(age/93)*155
	} else {
		v := e.drift
		switch e.move {
		case 1:
			v.X = math.Copysign(2.8, e.drift.X)
			v.Y *= .7
		case 2:
			v.X = 0
			v.Y *= .7
		case 3:
			v.X = math.Copysign(2.1, e.drift.X) * math.Sin(age/21)
		case 4:
			v.X = 2.85 * math.Sin(age/55)
		case 5:
			v.X = -2.85 * math.Sin(age/55)
		case 6:
			v.X = 3.5 * math.Cos(age/23)
		case 7:
			v.Y += 1.1 * math.Cos(age/28)
		case 8:
			v.X = clamp((f.Player.X-e.Pos.X)/72, -2, 2) + math.Sin(age/27)
		}
		e.Pos = e.Pos.add(v)
		if !e.Meteor && (e.Pos.X < 22 || e.Pos.X > Width-22) {
			e.drift.X = -e.drift.X
			e.Pos.X = clamp(e.Pos.X, 22, Width-22)
		}
	}
	if !e.Meteor && e.Pos.Y > 10 && e.Pos.Y < Height-20 && e.Age >= e.fireAt && f.clearedAt == 0 {
		f.enemyFire(e)
	}
	if e.HP > 0 && enemyHit(e, f.Player, 9) {
		f.damage(18)
		if !e.Boss {
			e.HP = 0
		}
	}
}

func (f *Flight) enemyFire(e *Enemy) {
	aim := f.Player.sub(e.Pos).angle()
	emit := func(x, angle, speed, radius float64, pattern int) {
		f.Bullets = append(f.Bullets, Bullet{Pos: Point{e.Pos.X + x, e.Pos.Y + 10}, Velocity: polar(angle, speed), Damage: 6 + f.Ship.Difficulty, Radius: radius, Pattern: pattern})
	}
	down, speed := math.Pi/2, 2.65+float64(f.Ship.Difficulty)*.18
	e.fireAt = e.Age + 82 + f.rng.IntN(64) - 5*f.Ship.Difficulty
	if e.Boss {
		for i := -3; i <= 3; i++ {
			emit(float64(i*12), aim+float64(i)*.22, speed+0.4, 5, Swirl)
		}
		e.fireAt = e.Age + max(23, 64-4*f.Ship.Stage-3*f.Ship.Difficulty)
		return
	}
	switch e.gun {
	case 0:
		emit(0, down, speed, 3, Machine)
	case 1:
		emit(0, down, speed, 6, Pulse)
	case 2, 3:
		offset := float64((e.gun - 1) * 9)
		emit(-offset, down, speed, 3, Machine)
		emit(offset, down, speed, 3, Machine)
	case 4, 6, 7, 8:
		r := 3.0
		if e.gun == 7 {
			r = 6
		}
		emit(0, aim, speed, r, Machine)
		if e.gun == 6 || e.gun == 8 {
			e.fireAt -= 36
		}
	case 5:
		for i := -1; i <= 1; i++ {
			emit(0, down+float64(i)*.2, speed, 4, Pulse)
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
		if e.gun == 13 {
			e.fireAt -= 30
		}
	case 14:
		emit(-8, aim-.18, speed, 4, Swirl)
		emit(8, aim+.18, speed, 4, Swirl)
	}
}

func enemyHit(e *Enemy, p Point, r float64) bool {
	radii := enemyRadii[e.Hull]
	if e.Boss {
		radii = Point{86, 47}
	} else if e.Meteor {
		radii = Point{16, 16}
	}
	x, y := (p.X-e.Pos.X)/(radii.X+r), (p.Y-e.Pos.Y)/(radii.Y+r)
	return x*x+y*y < 1
}

// Approximate the opaque area of each original enemy sprite, excluding thin wings.
var enemyRadii = [10]Point{
	{20, 25}, {29, 13}, {18, 30}, {19, 22}, {11, 9},
	{12, 20}, {24, 27}, {14, 14}, {26, 22}, {37, 25},
}

func (f *Flight) damage(damage int) {
	if f.Hit != 0 {
		return
	}
	f.Hit = 23
	f.event(HitSound)
	shield := min(f.Ship.Shield, damage)
	f.Ship.Shield -= shield
	f.Ship.Life = max(0, f.Ship.Life-(damage-shield))
	if f.Ship.Life == 0 {
		f.Bursts = append(f.Bursts, Burst{Pos: f.Player, Large: true})
		f.event(ExplodeSound)
	}
}

func (f *Flight) updateBullets() {
	f.Bullets = slices.DeleteFunc(f.Bullets, func(b Bullet) bool { return b.Age >= 230 })
	keep := f.Bullets[:0]
	for _, b := range f.Bullets {
		b.Age++
		if b.Friendly && (b.Pattern == Seeker || b.Pattern == Missile) {
			best := 230.0
			var target *Enemy
			for i := range f.Enemies {
				e := &f.Enemies[i]
				if e.HP <= 0 || e.Pos.Y > b.Pos.Y+8 {
					continue
				}
				d := e.Pos.sub(b.Pos)
				if d := math.Hypot(d.X, d.Y); d < best {
					best = d
					target = e
				}
			}
			if target != nil {
				b.Velocity = b.Velocity.scale(.89).add(target.Pos.sub(b.Pos).unit().scale(.72))
			}
		} else if !b.Friendly && b.Pattern == Missile {
			b.Velocity = b.Velocity.scale(.992).add(f.Player.sub(b.Pos).unit().scale(.026))
		}
		b.Pos = b.Pos.add(b.Velocity)
		if b.Pattern == Swirl {
			b.Pos.X += math.Cos(float64(b.Age)*.24) * 2
		}
		if b.Pos.X < -25 || b.Pos.X > Width+25 || b.Pos.Y < -25 || b.Pos.Y > Height+25 {
			continue
		}
		hit := false
		if b.Friendly {
			for i := range f.Enemies {
				e := &f.Enemies[i]
				if e.HP > 0 && enemyHit(e, b.Pos, b.Radius) {
					e.HP -= b.Damage
					e.Flash = 4
					hit = true
					break
				}
			}
		} else if touching(b.Pos, f.Player, b.Radius+7) {
			f.damage(b.Damage)
			hit = true
		}
		if !hit {
			keep = append(keep, b)
		}
	}
	f.Bullets = keep
}

func (f *Flight) leaveGroup(e Enemy, killed bool) {
	n := f.groups[e.Group]
	if n == 0 {
		return
	}
	if !killed {
		delete(f.groups, e.Group)
		return
	}
	if n > 1 {
		f.groups[e.Group] = n - 1
		return
	}
	delete(f.groups, e.Group)
	kind := Coin
	if f.rng.IntN(5) == 0 {
		kind = DropKind(1 + f.rng.IntN(3))
	}
	f.Drops = append(f.Drops, Drop{Pos: e.Pos, Kind: kind})
}

func (f *Flight) updateDrops() {
	keep := f.Drops[:0]
	for _, d := range f.Drops {
		d.Age++
		d.Pos.Y += 1.7
		if d.Pos.Y > Height+26 {
			continue
		}
		if touching(d.Pos, f.Player, 24) {
			switch d.Kind {
			case Coin:
				f.Ship.Credits += 1200 + f.Ship.Stage*300
			case Health:
				f.Ship.Life = min(f.Ship.MaxLife(), f.Ship.Life+28)
				f.event(HealSound)
			case Power:
				f.Ship.Shield = min(f.Ship.MaxShield(), f.Ship.Shield+36)
			case WeaponUp:
				for _, id := range f.Ship.Guns {
					if id != 0 {
						f.Ship.Power[id-1] = min(4, f.Ship.Power[id-1]+1)
					}
				}
			}
			f.event(PickupSound)
			continue
		}
		keep = append(keep, d)
	}
	f.Drops = keep
}
