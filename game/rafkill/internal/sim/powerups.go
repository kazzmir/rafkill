package sim

func (flight *Flight) dropEarnedPower() {
	if flight.Ship.PowerBonus < flight.Ship.PowerBonusGoal || flight.Ship.Life <= 0 {
		return
	}
	left := 25 + flight.rng.IntN(flight.WorldWidth()-50)
	flight.Drops = append(flight.Drops, Drop{Pos: Point{float64(left), -100}, Kind: Power})
	flight.Ship.PowerBonus = 0
	flight.Ship.PowerBonusGoal *= 3
}

func (flight *Flight) formationReward() DropKind {
	if flight.rng.IntN(50) == 0 {
		return Cloak
	}
	if flight.rng.IntN(60) == 0 {
		return Power
	}
	healthOdds := 21
	if flight.Ship.Life < 30 {
		healthOdds = 4
	}
	if flight.rng.IntN(healthOdds) == 0 {
		return Health
	}
	return Coin
}

// The original P pickup upgrades one randomly chosen primary gun that can
// still gain power. It does not restore shield or upgrade accessories.
func (flight *Flight) upgradePrimaryGun() {
	var available [5]int
	count := 0
	for _, id := range flight.Ship.Guns {
		if id == 0 {
			continue
		}
		index := id - 1
		power := flight.Ship.Power[index]
		if Weapons[index].ClampPower(power+1) > power {
			available[count] = index
			count++
		}
	}
	if count > 0 {
		flight.Ship.Power[available[flight.rng.IntN(count)]]++
	}
}
