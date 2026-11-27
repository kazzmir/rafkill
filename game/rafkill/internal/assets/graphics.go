package assets

import (
	"fmt"
	"image"
	"image/png"
	"io/fs"
	"path"
	"strconv"
	"strings"
)

// Graphics opens the extracted PNGs on files. Their numeric prefixes preserve
// the sprite indices in data/raptor.h, including contiguous animation frames.
func Graphics(files fs.FS) ([]image.Image, error) {
	const directory = "data/graphics"
	entries, err := fs.ReadDir(files, directory)
	if err != nil {
		return nil, err
	}
	var sprites []image.Image
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || path.Ext(name) != ".png" {
			continue
		}
		prefix, _, found := strings.Cut(name, "_")
		index, err := strconv.Atoi(prefix)
		if !found || err != nil || index != len(sprites) {
			return nil, fmt.Errorf("unexpected sprite filename %q: expected index %d", name, len(sprites))
		}
		filename := path.Join(directory, name)
		file, err := files.Open(filename)
		if err != nil {
			return nil, err
		}
		pixels, err := png.Decode(file)
		closeErr := file.Close()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", filename, err)
		}
		if closeErr != nil {
			return nil, closeErr
		}
		sprites = append(sprites, pixels)
	}
	if len(sprites) == 0 {
		return nil, fmt.Errorf("no sprites in %s", directory)
	}
	return sprites, nil
}
