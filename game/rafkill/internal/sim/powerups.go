package sim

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
