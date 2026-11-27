package assets

import (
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
	for _, name := range []string{"logosmoot.pcx", "buy-menu.pcx", "buy-scene.pcx"} {
		img, err := PCX(read(name))
		if err != nil {
			test.Fatal(name, err)
		}
		if img.Bounds().Dx() != 640 || img.Bounds().Dy() != 480 {
			test.Fatal(name, img.Bounds())
		}
	}
}

func TestTruncatedAssets(test *testing.T) {
	contents, err := data.Files.ReadFile("data/fonts.dat")
	if err != nil {
		test.Fatal(err)
	}
	for _, size := range []int{0, 4, 50, len(contents) / 2} {
		if _, err := Archive(contents[:size]); err == nil {
			test.Fatalf("accepted %d bytes of fonts.dat", size)
		}
	}
}
