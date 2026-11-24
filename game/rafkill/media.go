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
	"github.com/quasilyte/xm"
	"github.com/quasilyte/xm/xmfile"
)

const (
	bossSprite       = 0
	twirlSprite      = 1
	chainSprite      = 2
	coinSprite       = 6
	explosionSprite  = 26
	largeBurstSprite = 56
	healthSprite     = 85
	hullSprite       = 112
	meteorSprite     = 152
	powerSprite      = 172
	enemySprite      = 187
	weaponUpSprite   = 205
)

const (
	selectSFX  = 0
	menuSFX    = 1
	warningSFX = 2
	boomSFX    = 3
	fightSFX   = 5
	shotSFX    = 6
	healthSFX  = 7
	hitSFX     = 8
	powerSFX   = 10
)

type art struct {
	sprites     []*ebiten.Image
	title, shop *ebiten.Image
	terrain     [3][]byte
	palette     []color.RGBA
}

func loadArt() (*art, error) {
	out := &art{}
	read := func(name string) []byte { b, _ := data.Files.ReadFile("data/" + name); return b }
	objects, err := assets.Archive(read("raptor.dat"))
	if err != nil {
		return nil, err
	}
	out.sprites = make([]*ebiten.Image, len(objects))
	for i, obj := range objects {
		if obj.Kind == "BMP " {
			pixels, err := assets.Sprite(obj.Data)
			if err != nil {
				return nil, fmt.Errorf("sprite %d: %w", i, err)
			}
			out.sprites[i] = ebiten.NewImageFromImage(pixels)
		}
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
	for i := range out.terrain {
		out.terrain[i] = read(fmt.Sprintf("%d.pck", i+1))
	}
	palette := strings.NewReader(string(read("table.col")))
	var count int
	if _, err := fmt.Fscan(palette, &count); err != nil || count < 2 || count > 32 {
		return nil, fmt.Errorf("invalid background palette")
	}
	for range count {
		c := color.RGBA{A: 255}
		if _, err := fmt.Fscan(palette, &c.R, &c.G, &c.B); err != nil {
			return nil, err
		}
		out.palette = append(out.palette, c)
	}
	return out, nil
}

func (a *art) background(stage int) (*ebiten.Image, error) {
	i, j := (stage-1)%len(a.palette), stage%len(a.palette)
	img, err := assets.PCK(a.terrain[(stage-1)%len(a.terrain)], a.palette[i], a.palette[j])
	if err != nil {
		return nil, err
	}
	return ebiten.NewImageFromImage(img), nil
}

type mixer struct {
	ctx    *audio.Context
	clips  [][]byte
	voices []*audio.Player
	music  *audio.Player
	track  int
	muted  bool
}

func loadMixer(disabled bool) (*mixer, error) {
	m := &mixer{muted: disabled}
	if disabled {
		return m, nil
	}
	b, err := data.Files.ReadFile("data/sound.dat")
	if err != nil {
		return nil, err
	}
	objects, err := assets.Archive(b)
	if err != nil {
		return nil, err
	}
	m.ctx = audio.NewContext(44100)
	m.clips = make([][]byte, len(objects))
	for i, obj := range objects {
		if obj.Kind == "SAMP" {
			pcm, hz, err := assets.Sample(obj.Data)
			if err != nil {
				return nil, err
			}
			m.clips[i], err = io.ReadAll(audio.ResampleReader(bytes.NewReader(pcm), int64(len(pcm)), hz, 44100))
			if err != nil {
				return nil, err
			}
		}
	}
	return m, nil
}

func (m *mixer) play(id int, volume float64) {
	if m.muted {
		return
	}
	keep := m.voices[:0]
	for _, p := range m.voices {
		if p.IsPlaying() {
			keep = append(keep, p)
		} else {
			p.Close()
		}
	}
	m.voices = keep
	if len(m.voices) >= 16 {
		return
	}
	p := m.ctx.NewPlayerFromBytes(m.clips[id])
	p.SetVolume(volume)
	p.Play()
	m.voices = append(m.voices, p)
}

func (m *mixer) song(track int) {
	if m.ctx == nil || m.track == track {
		return
	}
	if m.music != nil {
		m.music.Close()
		m.music = nil
	}
	m.track = track
	if err := m.openSong(track); err != nil {
		log.Printf("music: %v", err)
	}
}

func decodeSong(track int) (*xm.Stream, error) {
	buf, err := data.Files.ReadFile(fmt.Sprintf("music/song%d.xm", track))
	if err != nil {
		return nil, err
	}
	module, err := xmfile.NewParser(xmfile.ParserConfig{}).ParseFromBytes(buf)
	if err != nil {
		return nil, err
	}
	stream := xm.NewStream()
	if err = stream.LoadModule(module, xm.LoadModuleConfig{}); err != nil {
		return nil, err
	}
	stream.SetLooping(true)
	return stream, nil
}

func (m *mixer) openSong(track int) error {
	stream, err := decodeSong(track)
	if err != nil {
		return err
	}
	m.music, err = m.ctx.NewPlayer(stream)
	if err != nil {
		return err
	}
	m.music.SetVolume(.28)
	if !m.muted {
		m.music.Play()
	}
	return nil
}

func (m *mixer) toggle() {
	if m.ctx == nil {
		return
	}
	m.muted = !m.muted
	if m.music != nil {
		if m.muted {
			m.music.Pause()
		} else {
			m.music.Play()
		}
	}
	if m.muted {
		for _, p := range m.voices {
			p.Close()
		}
		m.voices = nil
	}
}

func (m *mixer) close() {
	if m.music != nil {
		m.music.Close()
	}
	for _, p := range m.voices {
		p.Close()
	}
}
