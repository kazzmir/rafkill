package tracker

import (
	"encoding/binary"
	data "github.com/kazzmir/rafkill"
	"io"
	"math"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestTrackerLoopsAtEOF(test *testing.T) {
	restart := func() io.Reader { return strings.NewReader("abc") }
	stream := &loopStream{current: restart(), restart: restart}
	out := make([]byte, 8)
	if _, err := io.ReadFull(stream, out); err != nil || string(out) != "abcabcab" {
		test.Fatalf("unexpected looping stream %q: %v", out, err)
	}
}

func TestMissionTracksFindSupportedFormats(test *testing.T) {
	files := fstest.MapFS{
		"music/first.MOD": {}, "music/second.s3m": {}, "music/third.xm": {}, "music/fourth.it": {},
		"music/notes.txt": {}, "music/archive.xm/nested.xm": {}, "outside.xm": {},
	}
	want := []string{"music/first.MOD", "music/fourth.it", "music/second.s3m", "music/third.xm"}
	if got := missionTracks(files); !slices.Equal(got, want) {
		test.Fatalf("got %v, want %v", got, want)
	}
}

func TestTrackerMusic(test *testing.T) {
	tracks := missionTracks(data.Files)
	if len(tracks) < 2 {
		test.Fatal("expected multiple bundled mission tracks")
	}
	for _, track := range append([]string{"data/intro.mod"}, tracks...) {
		source, err := openTrack(data.Files, track)
		if err != nil {
			test.Fatalf("track %s: %v", track, err)
		}
		pcm := make([]byte, SampleRate*8*4) // Four seconds of stereo float32.
		if _, err := io.ReadFull(source, pcm); err != nil {
			test.Fatalf("track %s: %v", track, err)
		}
		var audible bool
		for offset := 0; offset < len(pcm); offset += 4 {
			sample := float64(math.Float32frombits(binary.LittleEndian.Uint32(pcm[offset:])))
			if math.IsNaN(sample) || math.IsInf(sample, 0) {
				test.Fatalf("track %s emitted an invalid sample", track)
			}
			audible = audible || math.Abs(sample) > .0001
		}
		if !audible {
			test.Fatalf("track %s decoded to silence", track)
		}
	}
}
