package sim

import "testing"

func TestFlightWidthAndCameraByDifficulty(test *testing.T) {
	for difficulty := 1; difficulty <= 5; difficulty++ {
		flight := NewFlight(NewShip(difficulty), Rules{}, 0)
		expected := Width
		if difficulty >= 3 {
			expected = 960
		}
		if flight.WorldWidth() != expected || flight.Player.Horizontal != float64(expected)/2 || flight.CameraLeft() != (expected-Width)/2 {
			test.Fatalf("difficulty %d: unexpected starting viewport", difficulty)
		}
		for range 200 {
			flight.movePlayer(Input{MoveX: 1})
		}
		if flight.Player.Horizontal != float64(expected-20) || flight.CameraLeft() != expected-Width {
			test.Fatalf("difficulty %d: did not reach right edge", difficulty)
		}
		for range 300 {
			flight.movePlayer(Input{MoveX: -1})
		}
		if flight.Player.Horizontal != 20 || flight.CameraLeft() != 0 {
			test.Fatalf("difficulty %d: did not reach left edge", difficulty)
		}
	}
}

func TestShotsCanHitEnemiesBeyondViewport(test *testing.T) {
	flight := NewFlight(NewShip(3), Rules{}, 0)
	flight.Enemies = []Enemy{{Pos: Point{880, 210}, HP: 5}}
	flight.Bullets = []Bullet{{Pos: Point{880, 230}, Velocity: Point{Vertical: -20}, Friendly: true, Damage: 5}}
	flight.updateBullets()
	if flight.Enemies[0].HP != 0 {
		test.Fatal("enemy beyond camera and screen width should still be hit")
	}
}
