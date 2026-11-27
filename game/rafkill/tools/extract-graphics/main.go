// Command extract-graphics converts the original Rafkill sprite archive to PNG.
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/kazzmir/rafkill/game/rafkill/internal/assets"
)

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9_-]+`)

func main() {
	source := flag.String("input", "", "path to the original Allegro datafile (required)")
	output := flag.String("output", "data/graphics", "extraction directory")
	flag.Parse()
	if *source == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := extract(*source, *output); err != nil {
		log.Fatal(err)
	}
}

func extract(source, output string) error {
	raw, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	objects, err := assets.Archive(raw)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(output, 0755); err != nil {
		return err
	}
	for index, object := range objects {
		name := strings.Trim(unsafeName.ReplaceAllString(object.Name, "_"), "_")
		if name == "" {
			name = "object"
		}
		stem := fmt.Sprintf("%03d_%s", index, name)
		if object.Kind != "BMP " {
			extension := strings.ToLower(strings.TrimSpace(object.Kind))
			extension = unsafeName.ReplaceAllString(extension, "_")
			if extension == "" || extension == "png" {
				extension = "bin"
			}
			if err := os.WriteFile(filepath.Join(output, stem+"."+extension), object.Data, 0644); err != nil {
				return err
			}
			continue
		}
		pixels, err := assets.Sprite(object.Data)
		if err != nil {
			return fmt.Errorf("%s: %w", stem, err)
		}
		file, err := os.Create(filepath.Join(output, stem+".png"))
		if err != nil {
			return err
		}
		err = png.Encode(file, pixels)
		closeErr := file.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}
