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
	for _, name := range []string{"raptor.dat", "sound.dat"} {
		objects, err := Archive(read(name))
		if err != nil {
			test.Fatal(name, err)
		}
		for index, obj := range objects {
			switch obj.Kind {
			case "BMP ":
				img, err := Sprite(obj.Data)
				if err != nil {
					test.Fatal(name, index, err)
				}
				if index == 0 && (img.Bounds().Dx() != 194 || img.RGBAAt(2, 0).A != 0) {
					test.Fatal("unexpected boss sprite")
				}
			case "SAMP":
				pcm, hz, err := Sample(obj.Data)
				if err != nil || len(pcm) == 0 || hz < 8000 {
					test.Fatal(name, index, err)
				}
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
	for _, name := range []string{"raptor.dat", "sound.dat"} {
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
