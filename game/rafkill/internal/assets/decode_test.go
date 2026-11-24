package assets

import (
	"fmt"
	"image/color"
	"testing"

	data "github.com/kazzmir/rafkill"
)

func TestOriginalAssets(t *testing.T) {
	read := func(name string) []byte {
		t.Helper()
		b, err := data.Files.ReadFile("data/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	for _, name := range []string{"raptor.dat", "sound.dat"} {
		objects, err := Archive(read(name))
		if err != nil {
			t.Fatal(name, err)
		}
		for i, obj := range objects {
			switch obj.Kind {
			case "BMP ":
				img, err := Sprite(obj.Data)
				if err != nil {
					t.Fatal(name, i, err)
				}
				if i == 0 && (img.Bounds().Dx() != 194 || img.RGBAAt(2, 0).A != 0) {
					t.Fatal("unexpected boss sprite")
				}
			case "SAMP":
				pcm, hz, err := Sample(obj.Data)
				if err != nil || len(pcm) == 0 || hz < 8000 {
					t.Fatal(name, i, err)
				}
			}
		}
	}
	for _, name := range []string{"logosmoot.pcx", "buy-menu.pcx", "buy-scene.pcx"} {
		img, err := PCX(read(name))
		if err != nil {
			t.Fatal(name, err)
		}
		if img.Bounds().Dx() != Width || img.Bounds().Dy() != Height {
			t.Fatal(name, img.Bounds())
		}
	}
	for i := 1; i <= 3; i++ {
		if _, err := PCK(read(fmt.Sprintf("%d.pck", i)), color.RGBA{}, color.RGBA{R: 255}); err != nil {
			t.Fatal(i, err)
		}
	}
}

func TestTruncatedAssets(t *testing.T) {
	for _, name := range []string{"raptor.dat", "sound.dat"} {
		b, err := data.Files.ReadFile("data/" + name)
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range []int{0, 4, 50, len(b) / 2} {
			if _, err := Archive(b[:n]); err == nil {
				t.Fatalf("accepted %d bytes of %s", n, name)
			}
		}
	}
	if _, err := PCK([]byte{3}, color.RGBA{}, color.RGBA{}); err == nil {
		t.Fatal("accepted truncated run")
	}
}
