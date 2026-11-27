package main

import (
	"testing"

	"github.com/kazzmir/rafkill/game/rafkill/internal/sim"
)

func TestRadarMapsWorldNotViewport(test *testing.T) {
	const worldWidth = 960
	left, _, validLeft := radarPoint(sim.Point{Horizontal: 40, Vertical: 200}, worldWidth)
	right, _, validRight := radarPoint(sim.Point{Horizontal: 920, Vertical: 200}, worldWidth)
	if !validLeft || !validRight || left >= right {
		test.Fatal("radar should show enemies on both sides of the camera")
	}
	if _, _, valid := radarPoint(sim.Point{Horizontal: 300, Vertical: -20}, worldWidth); valid {
		test.Fatal("unentered waves should not appear on radar")
	}
}
