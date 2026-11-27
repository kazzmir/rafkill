// Package tracker streams MOD, S3M, XM, and IT music as stereo float32 PCM.
package tracker

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"log"
	"math/rand/v2"
	"os"
	"path"
	"path/filepath"
	"strings"

	data "github.com/kazzmir/rafkill"
	"github.com/kazzmir/tracker/it"
	"github.com/kazzmir/tracker/mod"
	"github.com/kazzmir/tracker/s3m"
	"github.com/kazzmir/tracker/xm"
)

const SampleRate = 44100

func OpenIntro() (io.Reader, error) {
	return openTrack(data.Files, "data/intro.mod")
}

// OpenMission picks a fresh random track for each sortie. Local music/ takes
// precedence, with bundled tracks available when running from another directory.
func OpenMission() (io.Reader, error) {
	for _, files := range []fs.FS{os.DirFS("."), data.Files} {
		tracks := missionTracks(files)
		rand.Shuffle(len(tracks), func(first, second int) {
			tracks[first], tracks[second] = tracks[second], tracks[first]
		})
		for _, track := range tracks {
			stream, err := openTrack(files, track)
			if err == nil {
				return stream, nil
			}
			log.Printf("music: skipping %v", err)
		}
	}
	return nil, fmt.Errorf("no playable tracker modules in music/")
}

func missionTracks(files fs.FS) []string {
	entries, err := fs.ReadDir(files, "music")
	if err != nil {
		return nil
	}
	var tracks []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		switch strings.ToLower(path.Ext(entry.Name())) {
		case ".mod", ".s3m", ".xm", ".it":
			tracks = append(tracks, path.Join("music", entry.Name()))
		}
	}
	return tracks
}

func openTrack(files fs.FS, name string) (io.Reader, error) {
	contents, err := fs.ReadFile(files, name)
	if err != nil {
		return nil, err
	}
	return openModule(name, contents)
}

func OpenFile(path string) (io.Reader, error) {
	contents, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return openModule(path, contents)
}

func openModule(name string, contents []byte) (io.Reader, error) {
	source := bytes.NewReader(contents)
	logger := log.New(io.Discard, "", 0)
	var restart func() io.Reader
	switch strings.ToLower(filepath.Ext(name)) {
	case ".mod":
		module, err := mod.Load(source)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		restart = func() io.Reader { return mod.MakePlayer(module, SampleRate).RenderToPCM() }
	case ".s3m":
		module, err := s3m.Load(source, logger)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		restart = func() io.Reader { return s3m.MakePlayer(module, SampleRate).RenderToPCM() }
	case ".xm":
		module, err := xm.Load(source, logger)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		restart = func() io.Reader { return xm.MakePlayer(module, SampleRate).RenderToPCM() }
	case ".it":
		module, err := it.Load(source)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		restart = func() io.Reader { return it.MakePlayer(module, SampleRate).RenderToPCM() }
	default:
		return nil, fmt.Errorf("%s: expected a MOD, S3M, XM, or IT module", name)
	}
	return &loopStream{current: restart(), restart: restart}, nil
}

// RenderToPCM produces one pass. Start a fresh player at EOF so music loops
// without buffering the whole decoded song or keeping a worker goroutine.
type loopStream struct {
	current io.Reader
	restart func() io.Reader
}

func (stream *loopStream) Read(dst []byte) (int, error) {
	if len(dst) == 0 {
		return 0, nil
	}
	count, err := stream.current.Read(dst)
	if err != io.EOF {
		return count, err
	}
	stream.current = stream.restart()
	if count > 0 {
		return count, nil
	}
	count, err = stream.current.Read(dst)
	if count > 0 && err == io.EOF {
		return count, nil
	}
	return count, err
}
