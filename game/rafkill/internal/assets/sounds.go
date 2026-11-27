package assets

import (
	"fmt"
	"io"
	"io/fs"
	"path"

	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
)

// Sounds loads individual embedded Vorbis files as signed 16-bit stereo PCM.
func Sounds(files fs.FS, sampleRate int) (map[string][]byte, error) {
	const directory = "data/sound"
	entries, err := fs.ReadDir(files, directory)
	if err != nil {
		return nil, err
	}
	clips := make(map[string][]byte)
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || path.Ext(name) != ".ogg" {
			continue
		}
		clip, err := decodeSound(files, path.Join(directory, name), sampleRate)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		clips[name] = clip
	}
	if len(clips) == 0 {
		return nil, fmt.Errorf("no sound effects in %s", directory)
	}
	return clips, nil
}

func decodeSound(files fs.FS, filePath string, sampleRate int) ([]byte, error) {
	file, err := files.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	stream, err := vorbis.DecodeWithSampleRate(sampleRate, file)
	if err != nil {
		return nil, err
	}
	return io.ReadAll(stream)
}
