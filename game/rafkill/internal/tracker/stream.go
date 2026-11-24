// Package tracker streams Rafkill's original MOD and XM music as stereo PCM.
package tracker

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"github.com/gotracker/playback/format"
	"github.com/gotracker/playback/mixing"
	"github.com/gotracker/playback/mixing/sampling"
	"github.com/gotracker/playback/output"
	"github.com/gotracker/playback/player/feature"
	"github.com/gotracker/playback/player/machine"
	"github.com/gotracker/playback/player/machine/settings"
	"github.com/gotracker/playback/player/sampler"
	"github.com/gotracker/playback/song"
	data "github.com/kazzmir/rafkill"
)

const SampleRate = 44100

// trackerStream pulls one tracker tick at a time, on Ebitengine's audio thread.
// There is no rendering goroutine to cancel when changing songs.
type trackerStream struct {
	machine machine.MachineTicker
	sampler *sampler.Sampler
	pending []byte
}

// Open reads track zero (the intro) or one of the five mission tracks.
func Open(track int) (io.Reader, error) {
	kind, name := "xm", fmt.Sprintf("music/song%d.xm", track)
	if track == 0 {
		kind, name = "mod", "data/intro.mod"
	}
	raw, err := data.Files.ReadFile(name)
	if err != nil {
		return nil, err
	}
	features := []feature.Feature{feature.IgnoreUnknownEffect{Enabled: true}, feature.SongLoop{Count: -1}}
	music, decoder, err := format.LoadFromReader(kind, bytes.NewReader(raw), features)
	if err != nil {
		return nil, err
	}
	var config settings.UserSettings
	if err = decoder.ConvertFeaturesToSettings(&config, features); err != nil {
		return nil, err
	}
	player, err := machine.NewMachine(music, config)
	if err != nil {
		return nil, err
	}
	stream := &trackerStream{machine: player}
	mixer := mixing.Mixer{Channels: 2}
	stream.sampler = sampler.NewSampler(SampleRate, 2, 1, func(p *output.PremixData) {
		stream.pending = mixer.Flatten(p.SamplesLen, p.Data, p.MixerVolume, sampling.Format16BitLESigned)
	})
	return stream, nil
}

func (s *trackerStream) Read(dst []byte) (int, error) {
	n := 0
	for n < len(dst) {
		if len(s.pending) == 0 {
			err := s.machine.Tick(s.sampler)
			if errors.Is(err, song.ErrStopSong) {
				return n, io.EOF
			}
			if err != nil {
				return n, err
			}
			if len(s.pending) == 0 {
				return n, io.ErrNoProgress
			}
		}
		copied := copy(dst[n:], s.pending)
		n += copied
		s.pending = s.pending[copied:]
	}
	return n, nil
}
