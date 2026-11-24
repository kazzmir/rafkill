package tracker

import (
	"bytes"
	"io"
	"testing"
)

func TestTrackerMusic(t *testing.T) {
	for track := 0; track <= 5; track++ {
		source, err := Open(track)
		if err != nil {
			t.Fatalf("track %d: %v", track, err)
		}
		pcm := make([]byte, SampleRate*4*4)
		if _, err := io.ReadFull(source, pcm); err != nil {
			t.Fatalf("track %d: %v", track, err)
		}
		if bytes.Count(pcm, []byte{0}) == len(pcm) {
			t.Fatalf("track %d decoded to silence", track)
		}
	}
}
