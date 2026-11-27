// Command extract-sound converts an original Allegro sound archive to Ogg/Vorbis.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/kazzmir/rafkill/game/rafkill/internal/assets"
)

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9_-]+`)

func main() {
	source := flag.String("input", "", "path to the original Allegro sound archive (required)")
	output := flag.String("output", "data/sound", "extraction directory")
	flag.Parse()
	if *source == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := extract(*source, *output); err != nil {
		log.Fatal(err)
	}
}

func extract(source, output string) error {
	contents, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	objects, err := assets.Archive(contents)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(output, 0755); err != nil {
		return err
	}
	for index, object := range objects {
		name := strings.Trim(unsafeName.ReplaceAllString(object.Name, "_"), "_")
		if name == "" {
			name = "object"
		}
		stem := fmt.Sprintf("%03d_%s", index, name)
		if object.Kind != "SAMP" {
			extension := unsafeName.ReplaceAllString(strings.ToLower(strings.TrimSpace(object.Kind)), "_")
			if extension == "" || extension == "ogg" {
				extension = "bin"
			}
			if err := os.WriteFile(filepath.Join(output, stem+"."+extension), object.Data, 0644); err != nil {
				return err
			}
			continue
		}
		pcm, rate, err := assets.Sample(object.Data)
		if err != nil {
			return fmt.Errorf("%s: %w", stem, err)
		}
		// Sample expands the original mono signal to stereo. Keep just the first
		// channel so conversion does not change the gain or duplicate the data.
		command := exec.Command("ffmpeg", "-hide_banner", "-loglevel", "error", "-y",
			"-f", "s16le", "-ar", strconv.Itoa(rate), "-ac", "2", "-i", "pipe:0",
			"-af", "pan=mono|c0=c0", "-c:a", "libvorbis", "-q:a", "5", filepath.Join(output, stem+".ogg"))
		command.Stdin = bytes.NewReader(pcm)
		if details, err := command.CombinedOutput(); err != nil {
			return fmt.Errorf("%s: ffmpeg: %w: %s", stem, err, details)
		}
	}
	return nil
}
