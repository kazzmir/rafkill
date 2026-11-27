package assets

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"io/fs"
	"testing"

	data "github.com/kazzmir/rafkill"
)

func TestEmbeddedGraphicsMatchOriginalArchive(test *testing.T) {
	archive, err := fs.ReadFile(data.Files, "data/raptor.dat")
	if err != nil {
		test.Fatal(err)
	}
	objects, err := Archive(archive)
	if err != nil {
		test.Fatal(err)
	}
	sprites, err := Graphics(data.Files)
	if err != nil {
		test.Fatal(err)
	}
	expectedCount := 0
	for index, object := range objects {
		if object.Kind == "BMP " {
			expectedCount++
			if index >= len(sprites) {
				test.Fatalf("missing sprite %d (%s)", index, object.Name)
			}
			original, err := Sprite(object.Data)
			if err != nil {
				test.Fatal(err)
			}
			extracted := sprites[index]
			rgba := image.NewRGBA(extracted.Bounds())
			draw.Draw(rgba, rgba.Bounds(), extracted, extracted.Bounds().Min, draw.Src)
			if rgba.Bounds() != original.Bounds() || !bytes.Equal(rgba.Pix, original.Pix) {
				test.Fatalf("sprite %d (%s) changed during extraction", index, object.Name)
			}
		} else {
			filename := fmt.Sprintf("data/graphics/%03d_%s.info", index, object.Name)
			extracted, err := fs.ReadFile(data.Files, filename)
			if err != nil || !bytes.Equal(extracted, object.Data) {
				test.Fatalf("original metadata %s not preserved: %v", filename, err)
			}
		}
	}
	if len(sprites) != expectedCount {
		test.Fatalf("expected %d PNGs, loaded %d", expectedCount, len(sprites))
	}
}
