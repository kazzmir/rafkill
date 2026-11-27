// Package tracker streams MOD, S3M, XM, and IT music as stereo float32 PCM.
package tracker

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	data "github.com/kazzmir/rafkill"
	"github.com/kazzmir/tracker/it"
	"github.com/kazzmir/tracker/mod"
	"github.com/kazzmir/tracker/s3m"
	"github.com/kazzmir/tracker/xm"
)

const SampleRate = 44100

func Open(track int) (io.Reader, error) {
	name := fmt.Sprintf("music/song%d.xm", track)
	if track == 0 {
		name = "data/intro.mod"
	}
	contents, err := data.Files.ReadFile(name)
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
