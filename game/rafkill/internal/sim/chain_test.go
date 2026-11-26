package sim

import (
	"math"
	"testing"
)

func TestIronChainTetherAndSweep(test *testing.T) {
	flight := NewGunRange().Flight
	flight.fireChain()
	if head := flight.Bullets[0]; head.Pos != flight.Player.add(Point{3, 3}) || head.ChainAnchor != flight.Player || head.ChainFrame != 2 || head.Damage != 0 {
		test.Fatalf("unexpected starting head: %+v", head)
	}
	flight.updateBullets()
	flight.Player.Horizontal += 200
	flight.fireChain()
	head := flight.Bullets[len(flight.Bullets)-1]
	distance := head.Pos.sub(head.ChainAnchor)
	if math.Abs(math.Hypot(distance.Horizontal, distance.Vertical)-145) > 1e-9 || head.Damage == 0 {
		test.Fatalf("chain should limit reach and gain damage as it swings: %+v", head)
	}
	if len(flight.Bullets) <= 2 || flight.Bullets[1].ChainFrame != 0 {
		test.Fatal("missing invisible sweep samples")
	}
	flight.Enemies = []Enemy{{Pos: head.Pos, HP: 1000}}
	flight.updateBullets()
	health := flight.Enemies[0].HP
	if health >= 1000 {
		test.Fatal("chain should damage an enemy in its path")
	}
	flight.updateBullets()
	if len(flight.Bullets) != 0 || flight.Enemies[0].HP != health {
		test.Fatal("chain samples must expire after one tick")
	}
}

func TestIronChainResetsOnRelease(test *testing.T) {
	rangeState := NewGunRange()
	for range Weapons {
		if Weapons[rangeState.WeaponIndex].Pattern == Chain {
			break
		}
		rangeState.CycleWeapon(1)
	}
	rangeState.AdjustPower(4)
	if rangeState.Power != 0 {
		test.Fatal("iron chain is not upgradeable")
	}
	rangeState.Step(Input{Fire: true})
	rangeState.Step(Input{Fire: true, MoveX: 1})
	rangeState.Step(Input{})
	if rangeState.Flight.chain != (chainState{}) || len(rangeState.Flight.Bullets) != 0 {
		test.Fatal("release should retract chain and reset momentum")
	}
	rangeState.Step(Input{Fire: true})
	if head := rangeState.Flight.Bullets[0]; head.ChainFrame != 2 || head.Pos != head.ChainAnchor.add(Point{3, 3}) {
		test.Fatal("next chain should start beside the ship")
	}
}
