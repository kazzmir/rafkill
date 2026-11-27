package sim

import "testing"

func TestGunRangeFiresEveryWeapon(test *testing.T) {
	rangeState := NewGunRange()
	for index, weapon := range Weapons {
		if rangeState.WeaponIndex != index {
			test.Fatalf("selected %d, want %d", rangeState.WeaponIndex, index)
		}
		rangeState.Step(Input{Fire: true})
		if weapon.Pattern == Saber {
			for range 17 {
				rangeState.Step(Input{Fire: true})
			}
			rangeState.Step(Input{})
			rangeState.Step(Input{})
		}
		if weapon.Pattern == SwirlWave || weapon.Pattern == MassiveOrb {
			for range 20 {
				rangeState.Step(Input{Fire: true})
			}
			rangeState.Step(Input{})
		}
		if len(rangeState.Flight.Bullets) == 0 {
			test.Fatalf("%s did not fire", weapon.Name)
		}
		for _, bullet := range rangeState.Flight.Bullets {
			if !bullet.Friendly || bullet.Pattern != weapon.Pattern || bullet.Damage < weapon.Damage {
				test.Fatalf("%s fired unexpected bullet: %+v", weapon.Name, bullet)
			}
		}
		rangeState.CycleWeapon(1)
	}
	if rangeState.WeaponIndex != 0 {
		test.Fatal("forward cycling did not wrap")
	}
	rangeState.CycleWeapon(-1)
	if rangeState.WeaponIndex != WeaponCount-1 {
		test.Fatal("backward cycling did not wrap")
	}
}

func TestGunRangePowerAndTargets(test *testing.T) {
	rangeState := NewGunRange()
	rangeState.AdjustPower(-1)
	if rangeState.Power != 0 {
		test.Fatal("power went below zero")
	}
	rangeState.AdjustPower(5)
	if rangeState.Power != 4 {
		test.Fatal("power exceeded four")
	}
	rangeState.Step(Input{Fire: true})
	if bullet := rangeState.Flight.Bullets[0]; bullet.Damage != 2*Weapons[0].Damage {
		test.Fatal("power did not affect shot damage")
	}
	for range 40 {
		rangeState.Step(Input{})
	}
	if rangeState.Damage == 0 {
		test.Fatal("shot did not register damage on the target")
	}
	rangeState.Targets = false
	rangeState.Step(Input{})
	if len(rangeState.Flight.Enemies) != 0 {
		test.Fatal("targets did not toggle off")
	}
}
