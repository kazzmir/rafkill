package assets

import (
	"fmt"
	"image/color"
	"testing"

	data "github.com/kazzmir/rafkill"
)

func TestOriginalAssets(test *testing.T) {
	read := func(name string) []byte {
		test.Helper()
		contents, err := data.Files.ReadFile("data/" + name)
		if err != nil {
			test.Fatal(err)
		}
		return contents
	}
	objects, err := Archive(read("sound.dat"))
	if err != nil {
		test.Fatal(err)
	}
	for index, obj := range objects {
		if obj.Kind == "SAMP" {
			pcm, hz, err := Sample(obj.Data)
			if err != nil || len(pcm) == 0 || hz < 8000 {
				test.Fatalf("sound %d: %v", index, err)
			}
		}
	}
	for _, name := range []string{"logosmoot.pcx", "buy-menu.pcx", "buy-scene.pcx"} {
		img, err := PCX(read(name))
		if err != nil {
			test.Fatal(name, err)
		}
		if img.Bounds().Dx() != Width || img.Bounds().Dy() != Height {
			test.Fatal(name, img.Bounds())
		}
	}
	for mapNumber := 1; mapNumber <= 3; mapNumber++ {
		if _, err := PCK(read(fmt.Sprintf("%d.pck", mapNumber)), color.RGBA{}, color.RGBA{R: 255}); err != nil {
			test.Fatal(mapNumber, err)
		}
	}
}

func TestTruncatedAssets(test *testing.T) {
	for _, name := range []string{"fonts.dat", "sound.dat"} {
		contents, err := data.Files.ReadFile("data/" + name)
		if err != nil {
			test.Fatal(err)
		}
		for _, size := range []int{0, 4, 50, len(contents) / 2} {
			if _, err := Archive(contents[:size]); err == nil {
				test.Fatalf("accepted %d bytes of %s", size, name)
			}
		}
	}
	if _, err := PCK([]byte{3}, color.RGBA{}, color.RGBA{}); err == nil {
		test.Fatal("accepted truncated run")
	}
}
