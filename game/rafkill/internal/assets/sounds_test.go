package assets

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	data "github.com/kazzmir/rafkill"
)

func TestEmbeddedSounds(test *testing.T) {
	clips, err := Sounds(data.Files, 44100)
	if err != nil {
		test.Fatal(err)
	}
	if len(clips) != 12 {
		test.Fatalf("expected 12 clips, got %d", len(clips))
	}
	for index := range 12 {
		prefix := fmt.Sprintf("%03d_", index)
		found := false
		for name, pcm := range clips {
			if !strings.HasPrefix(name, prefix) {
				continue
			}
			found = true
			if len(pcm) == 0 || len(pcm)%4 != 0 || bytes.Count(pcm, []byte{0}) == len(pcm) {
				test.Fatalf("unplayable clip %s", name)
			}
		}
		if !found {
			test.Fatalf("missing clip %d", index)
		}
	}
}
