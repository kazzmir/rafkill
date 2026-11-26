package sprites

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/rafkill/game/rafkill/internal/sim"
)

func DrawSwirlCharge(dst *ebiten.Image, flight *sim.Flight) {
	if flight.SwirlCharge() == 0 {
		return
	}
	radius, shades := flight.SwirlRings()
	for band, shade := range shades {
		ring := radius - (sim.SwirlBands - 1) - band
		if ring <= 0 {
			continue
		}
		highlight := uint8((250*shade + sim.SwirlBands/2) / sim.SwirlBands)
		red := uint8(100 + (150*shade+sim.SwirlBands/2)/sim.SwirlBands)
		vector.StrokeCircle(dst, float32(flight.Player.Horizontal), float32(flight.Player.Vertical), float32(ring), 1, color.RGBA{red, highlight, highlight, 255}, false)
	}
}

func drawSwirlWave(dst *ebiten.Image, bullet sim.Bullet) {
	// Dissipate_WHull uses a 25-entry gradient from dark brown to bright red.
	shade := (bullet.SwirlLifetime - bullet.Age) * 24 / bullet.SwirlLifetime
	shade = max(0, min(shade, 24))
	ink := color.RGBA{uint8(10 + (235*shade+12)/25), uint8(10 - (10*shade+12)/25), uint8((5*shade + 12) / 25), 255}
	vector.FillCircle(dst, float32(bullet.Pos.Horizontal), float32(bullet.Pos.Vertical), 6, ink, false)
}
