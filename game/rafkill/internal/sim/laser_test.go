package sim

import (
	"math"
	"testing"
)

func TestLaserVolleys(test *testing.T) {
	for power, offsets := range [...][]float64{{0}, {-12, 12}, {-24, 24, -9, 9}, {0, -16, 16}, {0, -16, 16}} {
		flight := NewGunRange().Flight
		flight.fireLaser(power, 3)
		if len(flight.Bullets) != len(offsets) {
			test.Fatalf("power %d: incorrect volley size", power+1)
		}
		for index, bullet := range flight.Bullets {
			strength := 3
			if power == 4 || power == 3 && index == 0 {
				strength = 6
			}
			if bullet.Pos != flight.Player.add(Point{Horizontal: offsets[index]}) || bullet.Velocity != (Point{Vertical: -22}) || bullet.Damage != strength || bullet.LaserLife != 21 || bullet.LaserLength() != 31 {
				test.Fatalf("power %d shot %d: %+v", power+1, index, bullet)
			}
		}
	}
}

func TestLaserAimsOnlyInConeAndDoesNotHome(test *testing.T) {
	flight := NewGunRange().Flight
	flight.Enemies = []Enemy{{Pos: Point{400, 400}, HP: 100}}
	flight.fireLaser(0, 3)
	if flight.Bullets[0].Velocity != (Point{Vertical: -22}) {
		test.Fatal("laser should not aim outside the forward cone")
	}
	flight.Bullets = nil
	flight.Enemies = append(flight.Enemies, Enemy{Pos: Point{340, 310}, HP: 100})
	flight.fireLaser(0, 3)
	velocity := flight.Bullets[0].Velocity
	if !touching(velocity, polar(-80*math.Pi/180, 22), 1e-9) {
		test.Fatalf("laser did not aim at the eligible target: %+v", velocity)
	}
	flight.Enemies[1].Pos.Horizontal -= 40
	flight.updateBullets()
	if flight.Bullets[0].Velocity != velocity {
		test.Fatal("laser steered after launch")
	}
}

func TestLaserShrinksOnDistinctHits(test *testing.T) {
	flight := NewGunRange().Flight
	flight.fireLaser(0, 3)
	flight.Bullets[0].Velocity = Point{}
	target := flight.Player.add(Point{Vertical: 20})
	flight.Enemies = []Enemy{{Pos: target, Hull: 4, HP: 100}}
	flight.updateBullets()
	if bullet := flight.Bullets[0]; bullet.LaserLength() != 28 || flight.Enemies[0].HP != 97 {
		test.Fatal("laser should survive the hit and shorten")
	}
	flight.updateBullets()
	if flight.Bullets[0].LaserLife != 19 || flight.Enemies[0].HP != 97 {
		test.Fatal("overlap with the same target should not consume more life")
	}
	flight.Bullets[0].LaserLife = 1
	flight.Enemies = append(flight.Enemies, Enemy{Pos: flight.Player, HP: 100})
	flight.updateBullets()
	if len(flight.Bullets) != 0 || flight.Enemies[1].HP != 97 {
		test.Fatal("laser should disappear once it runs out of life")
	}
}
