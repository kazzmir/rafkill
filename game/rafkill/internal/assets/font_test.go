package assets

import (
	"testing"

	data "github.com/kazzmir/rafkill"
)

func TestOriginalMenuFont(test *testing.T) {
	contents, err := data.Files.ReadFile("data/fonts.dat")
	if err != nil {
		test.Fatal(err)
	}
	objects, err := Archive(contents)
	if err != nil {
		test.Fatal(err)
	}
	hud, err := MonoFont(objects[13].Data)
	if err != nil || len(hud) != 96 || hud['S'].Bounds().Dy() != 26 {
		test.Fatalf("unexpected LCD HUD font: %v", err)
	}
	glyphs, err := MonoFont(objects[28].Data)
	if err != nil {
		test.Fatal(err)
	}
	if len(glyphs) != 96 || glyphs['A'].Bounds().Dy() != 32 {
		test.Fatal("unexpected menu font dimensions")
	}
	pixels := glyphs['A'].Pix
	for offset := 3; offset < len(pixels); offset += 4 {
		if pixels[offset] == 255 {
			return
		}
	}
	test.Fatal("menu font did not decode a visible glyph")
}
