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
	stream.sampler = sampler.NewSampler(SampleRate, 2, 1, func(premix *output.PremixData) {
		stream.pending = mixer.Flatten(premix.SamplesLen, premix.Data, premix.MixerVolume, sampling.Format16BitLESigned)
	})
	return stream, nil
}

func (stream *trackerStream) Read(dst []byte) (int, error) {
	written := 0
	for written < len(dst) {
		if len(stream.pending) == 0 {
			err := stream.machine.Tick(stream.sampler)
			if errors.Is(err, song.ErrStopSong) {
				return written, io.EOF
			}
			if err != nil {
				return written, err
			}
			if len(stream.pending) == 0 {
				return written, io.ErrNoProgress
			}
		}
		copied := copy(dst[written:], stream.pending)
		written += copied
		stream.pending = stream.pending[copied:]
	}
	return written, nil
}
