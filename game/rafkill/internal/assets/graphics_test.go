package assets

import (
	"image"
	"testing"

	data "github.com/kazzmir/rafkill"
)

func TestEmbeddedGraphics(test *testing.T) {
	sprites, err := Graphics(data.Files)
	if err != nil {
		test.Fatal(err)
	}
	if len(sprites) != 226 {
		test.Fatalf("expected 226 sprites, got %d", len(sprites))
	}
	boss := sprites[0]
	if boss.Bounds() != image.Rect(0, 0, 194, 125) {
		test.Fatalf("unexpected boss sprite dimensions: %v", boss.Bounds())
	}
	_, _, _, alpha := boss.At(2, 0).RGBA()
	if alpha != 0 {
		test.Fatal("boss sprite's mask color should be transparent")
	}
}
