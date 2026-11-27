package main

import "testing"

func TestCreditTunnelRunsAtHalfSpeed(test *testing.T) {
	scene := newCreditScene(42)
	startDepth := scene.stars[len(scene.stars)-1].depth
	startX, startY := scene.centerX, scene.centerY
	scene.step()
	if scene.centerX != startX || scene.centerY != startY || scene.stars[len(scene.stars)-1].depth != startDepth || scene.textY != 456 {
		test.Fatal("the text should scroll while the tunnel waits")
	}
	scene.step()
	if (scene.centerX == startX && scene.centerY == startY) || scene.stars[len(scene.stars)-61].depth != startDepth-9 {
		test.Fatal("the tunnel and stars should advance on the second tick")
	}
}

func TestCreditScrollStopsAndCyclesColor(test *testing.T) {
	scene := newCreditScene(42)
	if scene.textY != 460 || scene.shade != -1 || len(scene.stars) == 0 {
		test.Fatal("credits should start below the screen with a warmed-up tunnel")
	}
	for range 89 {
		scene.step()
	}
	if scene.textY != 104 || scene.shade != -1 {
		test.Fatal("credits should remain white until they reach the top position")
	}
	scene.step()
	if scene.textY != 100 || scene.shade != 0 {
		test.Fatal("credits should stop scrolling and start cycling color")
	}
	for range 60 {
		scene.step()
	}
	if scene.textY != 100 || scene.shade != 0 {
		test.Fatal("credit palette should loop without scrolling further")
	}
	for _, star := range scene.stars {
		if star.depth <= star.tail || star.depth > creditDepth {
			test.Fatalf("invalid projected star depth: %+v", star)
		}
	}
}
