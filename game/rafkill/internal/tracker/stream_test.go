package tracker

import (
	"encoding/binary"
	"io"
	"math"
	"strings"
	"testing"
)

func TestTrackerLoopsAtEOF(test *testing.T) {
	restart := func() io.Reader { return strings.NewReader("abc") }
	stream := &loopStream{current: restart(), restart: restart}
	out := make([]byte, 8)
	if _, err := io.ReadFull(stream, out); err != nil || string(out) != "abcabcab" {
		test.Fatalf("unexpected looping stream %q: %v", out, err)
	}
}

func TestTrackerMusic(test *testing.T) {
	for track := 0; track <= 5; track++ {
		source, err := Open(track)
		if err != nil {
			test.Fatalf("track %d: %v", track, err)
		}
		pcm := make([]byte, SampleRate*8*4) // Four seconds of stereo float32.
		if _, err := io.ReadFull(source, pcm); err != nil {
			test.Fatalf("track %d: %v", track, err)
		}
		var audible bool
		for offset := 0; offset < len(pcm); offset += 4 {
			sample := float64(math.Float32frombits(binary.LittleEndian.Uint32(pcm[offset:])))
			if math.IsNaN(sample) || math.IsInf(sample, 0) {
				test.Fatalf("track %d emitted an invalid sample", track)
			}
			audible = audible || math.Abs(sample) > .0001
		}
		if !audible {
			test.Fatalf("track %d decoded to silence", track)
		}
	}
}
