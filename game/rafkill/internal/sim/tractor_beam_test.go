package sim

import (
	"slices"
	"testing"
)

func TestTractorBeamSegmentsFollowLock(test *testing.T) {
	flight := NewGunRange().Flight
	flight.Player = Point{320, 400}
	flight.Enemies = []Enemy{{Pos: Point{320, 300}, HP: 100}}
	flight.fireTractorBeam(1, 0)
	if len(flight.Bullets) != 20 {
		test.Fatalf("got %d segments, want 20", len(flight.Bullets))
	}
	for index, segment := range flight.Bullets {
		if segment.Pos != (Point{320, 400 - float64(index*5)}) || segment.Radius != 3 || segment.Damage != 1 || segment.TractorHue != 100 || segment.Velocity != (Point{}) || segment.Pattern != TractorBeam {
			test.Fatalf("unexpected segment %d: %+v", index, segment)
		}
	}
	lock := flight.tractorTarget
	flight.Enemies = slices.Insert(flight.Enemies, 0, Enemy{Pos: Point{500, 300}, HP: 100})
	flight.Enemies[1].Pos = Point{320, 350}
	flight.Bullets = nil
	flight.fireTractorBeam(1, 4)
	if flight.tractorTarget != lock || len(flight.Bullets) != 10 || flight.Bullets[0].Damage != 9 || flight.Bullets[0].TractorHue != 300 {
		test.Fatal("beam did not keep its moving target or scale with power")
	}
	flight.Enemies[1].HP = 0
	flight.Bullets = nil
	flight.fireTractorBeam(1, 0)
	if flight.tractorTarget == lock || flight.Enemies[0].id != flight.tractorTarget {
		test.Fatal("beam did not replace an invalid lock")
	}
}

func TestTractorBeamDamagesOnlyOnItsBirthTick(test *testing.T) {
	flight := NewGunRange().Flight
	flight.Player = Point{320, 400}
	flight.Enemies = []Enemy{{Pos: Point{320, 310}, HP: 100}, {Pos: Point{320, 240}, HP: 100}}
	flight.fireTractorBeam(1, 0)
	flight.updateBullets()
	remaining := flight.Enemies[0].HP
	if remaining >= 100 || flight.Enemies[1].HP != 100 || flight.Enemies[0].Pos != (Point{320, 310}) || len(flight.Bullets) == 0 {
		test.Fatal("beam should damage its target without pulling it or reaching beyond it")
	}
	flight.updateBullets()
	if len(flight.Bullets) != 0 || flight.Enemies[0].HP != remaining {
		test.Fatal("old segments should not linger or deal damage again")
	}
	flight.Enemies = nil
	flight.fireTractorBeam(1, 0)
	if len(flight.Bullets) != 0 || flight.tractorTarget != 0 {
		test.Fatal("beam must not fire without a target")
	}
}
