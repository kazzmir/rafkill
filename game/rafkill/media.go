package main

import (
	"bytes"
	"fmt"
	"image/color"
	"io"
	"log"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	data "github.com/kazzmir/rafkill"
	"github.com/kazzmir/rafkill/game/rafkill/internal/assets"
	"github.com/kazzmir/rafkill/game/rafkill/internal/sprites"
	"github.com/kazzmir/rafkill/game/rafkill/internal/tracker"
)

const (
	bossSprite       = 0
	coinSprite       = 6
	explosionSprite  = 26
	largeBurstSprite = 56
	healthSprite     = 85
	meteorSprite     = 152
	powerSprite      = 172
	enemySprite      = 187
	cloakSprite      = 205
)

const (
	menuSelectSFX = 0 // INTRO_MENU_SELECT in data/sound.h
	warningSFX    = 2
	boomSFX       = 3
	fightSFX      = 5
	shotSFX       = 6
	healthSFX     = 7
	hitSFX        = 8
	powerSFX      = 10
	sustainSFX    = 11 // SND_SUSTAIN in data/sound.h
)

type art struct {
	sprites           sprites.Sheet
	menuFont, hudFont menuFont
	title, shop       *ebiten.Image
	terrain           [3][]byte
	palette           []color.RGBA
}

func loadArt() (*art, error) {
	out := &art{}
	read := func(name string) []byte { contents, _ := data.Files.ReadFile("data/" + name); return contents }
	var err error
	out.sprites, err = sprites.Load()
	if err != nil {
		return nil, err
	}
	out.menuFont, out.hudFont, err = loadBitmapFonts()
	if err != nil {
		return nil, err
	}
	for _, entry := range []struct {
		name string
		dst  **ebiten.Image
	}{{"logosmoot.pcx", &out.title}, {"buy-scene.pcx", &out.shop}} {
		pixels, err := assets.PCX(read(entry.name))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", entry.name, err)
		}
		*entry.dst = ebiten.NewImageFromImage(pixels)
	}
	for index := range out.terrain {
		out.terrain[index] = read(fmt.Sprintf("%d.pck", index+1))
	}
	palette := strings.NewReader(string(read("table.col")))
	var count int
	if _, err := fmt.Fscan(palette, &count); err != nil || count < 2 || count > 32 {
		return nil, fmt.Errorf("invalid background palette")
	}
	for range count {
		shade := color.RGBA{A: 255}
		if _, err := fmt.Fscan(palette, &shade.R, &shade.G, &shade.B); err != nil {
			return nil, err
		}
		out.palette = append(out.palette, shade)
	}
	return out, nil
}

func (artwork *art) background(stage int) (*ebiten.Image, error) {
	first, last := (stage-1)%len(artwork.palette), stage%len(artwork.palette)
	img, err := assets.PCK(artwork.terrain[(stage-1)%len(artwork.terrain)], artwork.palette[first], artwork.palette[last])
	if err != nil {
		return nil, err
	}
	return ebiten.NewImageFromImage(img), nil
}

type mixer struct {
	ctx          *audio.Context
	clips        [][]byte
	voices       []*audio.Player
	music        *audio.Player
	missionMusic string
	playingIntro bool
	muted        bool
}

func loadMixer(disabled bool) (*mixer, error) {
	sound := &mixer{muted: disabled}
	if disabled {
		return sound, nil
	}
	contents, err := data.Files.ReadFile("data/sound.dat")
	if err != nil {
		return nil, err
	}
	objects, err := assets.Archive(contents)
	if err != nil {
		return nil, err
	}
	sound.ctx = audio.NewContext(tracker.SampleRate)
	sound.clips = make([][]byte, len(objects))
	for index, obj := range objects {
		if obj.Kind == "SAMP" {
			pcm, hz, err := assets.Sample(obj.Data)
			if err != nil {
				return nil, err
			}
			sound.clips[index], err = io.ReadAll(audio.ResampleReader(bytes.NewReader(pcm), int64(len(pcm)), hz, tracker.SampleRate))
			if err != nil {
				return nil, err
			}
		}
	}
	return sound, nil
}

func (sound *mixer) menuSelectionChanged(previous, selected int) {
	if previous != selected {
		sound.play(menuSelectSFX, .35)
	}
}

func (sound *mixer) play(id int, volume float64) {
	if sound.muted {
		return
	}
	keep := sound.voices[:0]
	for _, voice := range sound.voices {
		if voice.IsPlaying() {
			keep = append(keep, voice)
		} else {
			voice.Close()
		}
	}
	sound.voices = keep
	if len(sound.voices) >= 16 {
		return
	}
	voice := sound.ctx.NewPlayerFromBytes(sound.clips[id])
	voice.SetVolume(volume)
	voice.Play()
	sound.voices = append(sound.voices, voice)
}

func (sound *mixer) introSong() {
	if sound.music != nil && sound.playingIntro {
		return
	}
	sound.song(true)
}

func (sound *mixer) missionSong() {
	sound.song(false)
}

func (sound *mixer) song(intro bool) {
	if sound.ctx == nil {
		return
	}
	if sound.music != nil {
		sound.music.Close()
		sound.music = nil
	}
	sound.playingIntro = intro
	if err := sound.openSong(intro); err != nil {
		log.Printf("music: %v", err)
	}
}

func (sound *mixer) openSong(intro bool) error {
	var stream io.Reader
	var err error
	if !intro && sound.missionMusic != "" {
		stream, err = tracker.OpenFile(sound.missionMusic)
		if err != nil {
			log.Printf("custom music: %v; using the original track", err)
		}
	}
	if stream == nil {
		if intro {
			stream, err = tracker.OpenIntro()
		} else {
			stream, err = tracker.OpenMission()
		}
	}
	if err != nil {
		return err
	}
	sound.music, err = sound.ctx.NewPlayerF32(stream)
	if err != nil {
		return err
	}
	sound.music.SetVolume(.28)
	if !sound.muted {
		sound.music.Play()
	}
	return nil
}

func (sound *mixer) toggle() {
	if sound.ctx == nil {
		return
	}
	sound.muted = !sound.muted
	if sound.music != nil {
		if sound.muted {
			sound.music.Pause()
		} else {
			sound.music.Play()
		}
	}
	if sound.muted {
		for _, voice := range sound.voices {
			voice.Close()
		}
		sound.voices = nil
	}
}

func (sound *mixer) close() {
	if sound.music != nil {
		sound.music.Close()
	}
	for _, voice := range sound.voices {
		voice.Close()
	}
}
