package main

import (
	"bytes"
	"math"
	"math/rand/v2"
	"testing"
)

func TestTerrainIsSeededAndCoversWideField(test *testing.T) {
	first := generateTerrain(960, 480, 12)
	same := generateTerrain(960, 480, 12)
	different := generateTerrain(960, 480, 30)
	if first.Bounds().Dx() != 960 || first.Bounds().Dy() != 480 {
		test.Fatal("terrain did not cover the whole field")
	}
	if !bytes.Equal(first.Pix, same.Pix) || bytes.Equal(first.Pix, different.Pix) {
		test.Fatal("terrain should vary only when its seed changes")
	}
	for row := 0; row < 480; row += 10 {
		for col := 0; col < 320; col += 10 {
			if first.RGBAAt(col, row) != first.RGBAAt(col+640, row) {
				return
			}
		}
	}
	test.Fatal("extra battlefield width repeats the first screen")
}

func TestTerrainWrapsVertically(test *testing.T) {
	texture := generateTerrain(640, 480, 1)
	for col := range 640 {
		top, bottom := texture.RGBAAt(col, 0), texture.RGBAAt(col, 479)
		if absChannel(top.R, bottom.R) > 3 || absChannel(top.G, bottom.G) > 3 || absChannel(top.B, bottom.B) > 3 {
			test.Fatalf("visible color jump at vertical seam in column %d", col)
		}
	}
	rng := rand.New(rand.NewPCG(1, 2))
	noise := newTerrainNoise(rng, 4, 8)
	if math.Abs(noise.sample(-.1, .97)-noise.sample(.9, -.03)) > 1e-9 {
		test.Fatal("warped coordinates did not wrap correctly")
	}
}

func absChannel(first, second uint8) int {
	return max(int(first), int(second)) - min(int(first), int(second))
}
