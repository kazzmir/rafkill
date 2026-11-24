package tracker

import (
	"bytes"
	"io"
	"testing"
)

func TestTrackerMusic(test *testing.T) {
	for track := 0; track <= 5; track++ {
		source, err := Open(track)
		if err != nil {
			test.Fatalf("track %d: %v", track, err)
		}
		pcm := make([]byte, SampleRate*4*4)
		if _, err := io.ReadFull(source, pcm); err != nil {
			test.Fatalf("track %d: %v", track, err)
		}
		if bytes.Count(pcm, []byte{0}) == len(pcm) {
			test.Fatalf("track %d decoded to silence", track)
		}
	}
}
