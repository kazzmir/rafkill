package sim

import (
	"math"
	"slices"
	"testing"
)

func TestShatterGunLaunchAndImpact(test *testing.T) {
	for power := 0; power <= 4; power++ {
		strength := 6 + power*2
		flight := NewGunRange().Flight
		flight.fireShatter(strength)
		if len(flight.Bullets) != 1 {
			test.Fatalf("power %d: expected one shell", power+1)
		}
		shell := flight.Bullets[0]
		if shell.Pos != flight.Player || shell.Velocity != (Point{Vertical: -16.8}) || shell.Damage != strength || shell.Radius != float64(strength) || shell.Pattern != Shatter {
			test.Fatalf("power %d: unexpected shell %+v", power+1, shell)
		}
		impact := shell.Pos.add(shell.Velocity)
		flight.Enemies = []Enemy{{Pos: impact, HP: 100}}
		flight.updateBullets()
		if flight.Enemies[0].HP != 100-strength || len(flight.Bullets) != strength*4 || !slices.Contains(flight.Events, ShatterSound) {
			test.Fatalf("power %d: expected impact damage and %d fragments", power+1, strength*4)
		}
		for _, fragment := range flight.Bullets {
			speed := math.Hypot(fragment.Velocity.Horizontal, fragment.Velocity.Vertical)
			if fragment.Pos != impact || fragment.Pattern != ShatterFragment || fragment.fragmentHits != strength/3+1 || fragment.Damage != 1 || !fragment.Friendly || speed < 8-1e-9 || speed > 11.8+1e-9 {
				test.Fatalf("power %d: unexpected fragment %+v", power+1, fragment)
			}
		}
	}
}

func TestShatterMissDoesNotFragment(test *testing.T) {
	flight := NewGunRange().Flight
	flight.Player.Vertical = 1
	flight.fireShatter(6)
	for range 3 {
		flight.updateBullets()
	}
	if len(flight.Bullets) != 0 || slices.Contains(flight.Events, ShatterSound) {
		test.Fatal("off-screen shell must not shatter")
	}
}

func TestShatterFragmentCanHitMoreThanOnce(test *testing.T) {
	flight := NewGunRange().Flight
	flight.Enemies = []Enemy{{Pos: flight.Player, HP: 10}}
	flight.Bullets = []Bullet{{Pos: flight.Player, Pattern: ShatterFragment, Friendly: true, Damage: 1, fragmentHits: 2}}
	flight.updateBullets()
	if len(flight.Bullets) != 1 || flight.Bullets[0].fragmentHits != 1 {
		test.Fatal("fragment did not survive its first hit")
	}
	flight.updateBullets()
	if len(flight.Bullets) != 0 || flight.Enemies[0].HP != 8 {
		test.Fatal("fragment did not exhaust its hit budget")
	}
}
