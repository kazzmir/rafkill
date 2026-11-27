package main

import "testing"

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
