package sim

import (
	"math"
	"slices"
	"testing"
)

func TestTrackerLifetimeByPower(test *testing.T) {
	for power := range 5 {
		flight := NewGunRange().Flight
		flight.fireTracker(power, 2)
		orb := flight.Bullets[0]
		lifetime := (5 + power) * TicksPerSecond
		// Start just before expiration, on screen, to isolate age from culling.
		orb.Age = lifetime - 1
		flight.Bullets = []Bullet{orb}
		flight.updateBullets()
		if len(flight.Bullets) != 1 || flight.Bullets[0].Age != lifetime {
			test.Fatalf("power %d: orb expired before its last tick", power+1)
		}
		flight.updateBullets()
		if len(flight.Bullets) != 0 {
			test.Fatalf("power %d: orb survived past %d ticks", power+1, lifetime)
		}
	}
}

func TestTrackerVolumeAndSpeed(test *testing.T) {
	for power := 0; power <= 4; power++ {
		flight := NewGunRange().Flight
		flight.fireTracker(power, 2)
		if len(flight.Bullets) != power+1 {
			test.Fatalf("power %d: got %d orbs", power+1, len(flight.Bullets))
		}
		flight.updateBullets()
		for _, orb := range flight.Bullets {
			if orb.trackerLife != 10+power*8 || orb.Damage != 2 || orb.trackerHeading != 90 || !touching(orb.Velocity, Point{Vertical: -2.1}, 1e-9) {
				test.Fatalf("power %d: unexpected orb %+v", power+1, orb)
			}
		}
	}
}

func TestTrackerRetainsTargetAndTurnsGradually(test *testing.T) {
	flight := NewGunRange().Flight
	flight.Enemies = []Enemy{{Pos: Point{500, 300}, HP: 100}}
	flight.fireTracker(0, 2)
	orb := &flight.Bullets[0]
	turned := false
	for range 12 {
		previous := orb.trackerHeading
		flight.steerTracker(orb)
		if orb.trackerHeading != previous && orb.trackerHeading != previous-2 {
			test.Fatal("tracker should turn only two degrees toward its target")
		}
		if orb.trackerHeading != 90 {
			turned = true
		}
		if speed := math.Hypot(orb.Velocity.Horizontal, orb.Velocity.Vertical); math.Abs(speed-2.1) > 1e-9 {
			test.Fatal("tracker changed speed while turning")
		}
	}
	if !turned {
		test.Fatal("tracker never turned")
	}
	lock := orb.trackerTarget
	flight.Enemies = append(flight.Enemies, Enemy{Pos: Point{330, 400}, HP: 100})
	flight.steerTracker(orb)
	if orb.trackerTarget != lock {
		test.Fatal("tracker abandoned a live target")
	}
	flight.Enemies = slices.Delete(flight.Enemies, 0, 1)
	flight.steerTracker(orb)
	if orb.trackerTarget == 0 || orb.trackerTarget == lock {
		test.Fatal("tracker did not acquire a replacement")
	}
}

func TestTrackerContactSpendsHullLifeOnlyOncePerEnemy(test *testing.T) {
	flight := NewGunRange().Flight
	flight.Enemies = []Enemy{{Pos: Point{320, 400}, HP: 100}}
	flight.fireTracker(0, 2)
	for range 4 {
		flight.updateBullets()
	}
	if len(flight.Bullets) != 1 || flight.Bullets[0].trackerLife != 6 || flight.Enemies[0].HP != 98 {
		test.Fatal("orb should survive and hit the same enemy only once")
	}
	orb := flight.Bullets[0]
	for range 2 {
		enemy := Enemy{HP: 100}
		if !flight.trackerContact(&orb, &enemy) {
			test.Fatal("orb should hit new enemies")
		}
	}
	if orb.trackerLife > 0 {
		test.Fatal("expected contact damage to exhaust the orb's life")
	}
}
