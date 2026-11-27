package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/rafkill/game/rafkill/internal/sim"
)

const radarWidth, radarHeight = 100, 80

// radarPoint maps world positions, including ships beyond the camera edges.
func radarPoint(position sim.Point, worldWidth int) (float32, float32, bool) {
	if position.Horizontal < 0 || position.Horizontal >= float64(worldWidth) || position.Vertical < 0 || position.Vertical >= sim.Height {
		return 0, 0, false
	}
	return float32(position.Horizontal)*float32(radarWidth-4)/float32(worldWidth) + 2, float32(position.Vertical)*float32(radarHeight-4)/sim.Height + 2, true
}

func drawRadar(dst *ebiten.Image, flight *sim.Flight) {
	const left, top = 12, 0
	rect(dst, left, top, radarWidth, radarHeight, color.NRGBA{10, 60, 30, 192})
	edge := color.RGBA{200, 200, 200, 255}
	rect(dst, left, top, radarWidth, 1, edge)
	rect(dst, left, top+radarHeight-1, radarWidth, 1, edge)
	rect(dst, left, top, 1, radarHeight, edge)
	rect(dst, left+radarWidth-1, top, 1, radarHeight, edge)
	worldWidth := flight.WorldWidth()
	scale := float32(radarWidth-4) / float32(worldWidth)
	viewport := color.NRGBA{148, 205, 168, 122}
	start := left + 2 + float32(flight.CameraLeft())*scale
	rect(dst, start, top+2, 1, radarHeight-4, viewport)
	rect(dst, start+sim.Width*scale-1, top+2, 1, radarHeight-4, viewport)
	for _, enemy := range flight.Enemies {
		if enemy.HP <= 0 {
			continue
		}
		if posX, posY, visible := radarPoint(enemy.Pos, worldWidth); visible {
			radius := float32(1.5)
			if enemy.Boss {
				radius = 2.5
			}
			vector.FillCircle(dst, left+posX, top+posY, radius, color.RGBA{230, 125, 18, 255}, false)
		}
	}
	if posX, posY, visible := radarPoint(flight.Player, worldWidth); visible && flight.Ship.Life > 0 {
		vector.FillCircle(dst, left+posX, top+posY, 2, color.RGBA{100, 230, 50, 255}, false)
	}
}
