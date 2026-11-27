package main

import (
	"image"
	"math"
	"math/rand/v2"
)

var terrainColors = [...][3]byte{
	{50, 15, 70}, {3, 57, 35}, {53, 24, 35}, {25, 4, 98}, {93, 78, 45},
	{12, 36, 82}, {12, 64, 76}, {30, 52, 66}, // Midnight blue, deep teal, blue slate.
	{37, 61, 14}, {53, 63, 35}, // Moss and olive.
	{102, 45, 20}, {79, 19, 25}, {72, 46, 56}, // Rust, wine, dusty mauve.
	{9, 15, 35}, {59, 38, 85}, // Near-black navy and indigo.
}

// generateTerrain makes a vertically seamless texture for the entire playfield.
// Warped layers of smooth noise give the old two-color terrain its cloudy look.
func generateTerrain(width, height int, seed uint64) *image.RGBA {
	rng := rand.New(rand.NewPCG(seed, seed^0x619dae3d))
	first := rng.IntN(len(terrainColors))
	second := (first + 1 + rng.IntN(len(terrainColors)-1)) % len(terrainColors)
	var palette [128][4]byte
	for shade := range palette {
		for channel := range 3 {
			low, high := int(terrainColors[first][channel]), int(terrainColors[second][channel])
			palette[shade][channel] = byte((low*(127-shade) + high*shade) / 127)
		}
		palette[shade][3] = 255
	}
	columns := max(2, width/160)
	coarse := newTerrainNoise(rng, columns, 4)
	middle := newTerrainNoise(rng, columns*2, 8)
	detail := newTerrainNoise(rng, columns*4, 16)
	warpX := newTerrainNoise(rng, columns, 3)
	warpY := newTerrainNoise(rng, columns, 3)
	pixels := image.NewRGBA(image.Rect(0, 0, width, height))
	for row := 0; row < height; row++ {
		vertical := float64(row) / float64(height)
		for col := 0; col < width; col++ {
			horizontal := float64(col) / float64(width)
			warpedX := horizontal + (warpX.sample(horizontal, vertical)-.5)*.15
			warpedY := vertical + (warpY.sample(horizontal, vertical)-.5)*.19
			value := .63*coarse.sample(warpedX, warpedY) + .28*middle.sample(warpedX, warpedY) + .09*detail.sample(warpedX, warpedY)
			shade := int(max(0, min(1, (value-.5)*1.55+.5)) * 127)
			copy(pixels.Pix[row*pixels.Stride+col*4:], palette[shade][:])
		}
	}
	return pixels
}

type terrainNoise struct {
	columns, rows int
	values        []float64
}

func newTerrainNoise(rng *rand.Rand, columns, rows int) terrainNoise {
	noise := terrainNoise{columns: columns, rows: rows, values: make([]float64, columns*rows)}
	for index := range noise.values {
		noise.values[index] = rng.Float64()
	}
	return noise
}

func (noise terrainNoise) sample(horizontal, vertical float64) float64 {
	// Wrap in both axes before interpolation, including negative warped inputs.
	horizontal = (horizontal - math.Floor(horizontal)) * float64(noise.columns)
	vertical = (vertical - math.Floor(vertical)) * float64(noise.rows)
	col, row := int(horizontal), int(vertical)
	nextCol, nextRow := (col+1)%noise.columns, (row+1)%noise.rows
	mixX, mixY := terrainEase(horizontal-float64(col)), terrainEase(vertical-float64(row))
	top := terrainMix(noise.values[row*noise.columns+col], noise.values[row*noise.columns+nextCol], mixX)
	bottom := terrainMix(noise.values[nextRow*noise.columns+col], noise.values[nextRow*noise.columns+nextCol], mixX)
	return terrainMix(top, bottom, mixY)
}

func terrainEase(weight float64) float64               { return weight * weight * (3 - 2*weight) }
func terrainMix(first, second, weight float64) float64 { return first + (second-first)*weight }
