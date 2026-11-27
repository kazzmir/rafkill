package sim

import (
	"slices"
	"testing"
)

func TestEnemyHitSoundTracksDamageAndDeduplicates(test *testing.T) {
	flight := NewGunRange().Flight
	flight.Enemies = []Enemy{{Pos: Point{320, 200}, HP: 30}}
	flight.Bullets = []Bullet{{Pos: Point{200, 100}, Friendly: true, Damage: 5}}
	flight.updateBullets()
	if slices.Contains(flight.Events, EnemyHitSound) {
		test.Fatal("a missed shot should not play an impact")
	}
	flight.Bullets = []Bullet{{Pos: flight.Enemies[0].Pos, Friendly: true, Damage: 5}, {Pos: flight.Enemies[0].Pos, Friendly: true, Damage: 5}}
	flight.updateBullets()
	if !slices.Equal(flight.Events, []Event{EnemyHitSound}) || flight.Enemies[0].HP != 20 {
		test.Fatal("simultaneous hits should deal damage but play one impact sound")
	}
	flight.Events = nil
	flight.Bullets = []Bullet{{Pos: flight.Player, Damage: 5}}
	flight.updateBullets()
	if !slices.Equal(flight.Events, []Event{HitSound}) {
		test.Fatal("player impact should retain its separate sound")
	}
}
