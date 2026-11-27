package sim

// GunRange exercises one weapon at a time with the campaign's movement,
// projectile and collision logic, but without enemy waves or incoming fire.
type GunRange struct {
	Flight      *Flight
	WeaponIndex int
	Power       int
	Targets     bool
	Damage      int
}

func NewGunRange() *GunRange {
	return &GunRange{Flight: NewFlight(NewShip(2), Rules{}, 1), Targets: true}
}

func (rangeState *GunRange) CycleWeapon(direction int) {
	rangeState.WeaponIndex = (rangeState.WeaponIndex + direction + WeaponCount) % WeaponCount
	rangeState.Power = Weapons[rangeState.WeaponIndex].ClampPower(rangeState.Power)
	rangeState.Flight.beam.resetBurst()
	rangeState.Flight.saber = saberState{}
	rangeState.Flight.swirl = swirlState{}
	rangeState.Flight.chain = chainState{}
	rangeState.Flight.massive = massiveState{}
	rangeState.Flight.cooldown[rangeState.WeaponIndex] = 0
	rangeState.Flight.Bullets = rangeState.Flight.Bullets[:0]
	rangeState.Damage = 0
}

func (rangeState *GunRange) AdjustPower(amount int) {
	weapon := Weapons[rangeState.WeaponIndex]
	power := weapon.ClampPower(rangeState.Power + amount)
	if power != rangeState.Power && weapon.Pattern == Beam {
		rangeState.Flight.beam.resetBurst()
		rangeState.Flight.cooldown[rangeState.WeaponIndex] = 0
	}
	rangeState.Power = power
}

var gunRangeTargets = [...]Point{{160, 160}, {320, 125}, {480, 160}}

func (rangeState *GunRange) Step(input Input) {
	flight := rangeState.Flight
	flight.Ticks++
	flight.Events = flight.Events[:0]
	flight.movePlayer(input)
	flight.tickCooldowns()
	if !rangeState.Targets {
		flight.Enemies = flight.Enemies[:0]
	} else if len(flight.Enemies) == 0 {
		for _, position := range gunRangeTargets {
			flight.Enemies = append(flight.Enemies, Enemy{Pos: position, Hull: 4, HP: 10000, MaxHP: 10000})
		}
	}
	for index := range flight.Enemies {
		flight.Enemies[index].Flash = max(0, flight.Enemies[index].Flash-1)
	}
	if input.Fire {
		flight.fireWeapon(rangeState.WeaponIndex, rangeState.Power)
	} else {
		flight.beam.resetBurst()
		flight.releaseWeapon(Weapons[rangeState.WeaponIndex].Pattern)
	}
	flight.updateBullets()
	for index := range flight.Enemies {
		target := &flight.Enemies[index]
		rangeState.Damage += target.MaxHP - target.HP
		target.HP = target.MaxHP
		if target.Pos.Horizontal < 0 || target.Pos.Horizontal > Width || target.Pos.Vertical < 55 || target.Pos.Vertical > Height {
			target.Pos = gunRangeTargets[index%len(gunRangeTargets)]
		}
	}
}
