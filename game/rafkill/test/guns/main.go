// guns is an interactive test range for Rafkill's player weapons.
package main

import (
	"fmt"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/rafkill/game/rafkill/internal/sim"
	"github.com/kazzmir/rafkill/game/rafkill/internal/sprites"
)

type rangeGame struct {
	rangeState *sim.GunRange
	sheet      sprites.Sheet
}

func main() {
	sheet, err := sprites.Load()
	if err != nil {
		log.Fatal(err)
	}
	ebiten.SetTPS(sim.TicksPerSecond)
	ebiten.SetWindowTitle("Rafkill Gun Range")
	ebiten.SetWindowSize(960, 720)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetCursorMode(ebiten.CursorModeHidden)
	if err := ebiten.RunGame(&rangeGame{rangeState: sim.NewGunRange(), sheet: sheet}); err != nil {
		log.Fatal(err)
	}
}

func keyAxis(positive, negative ebiten.Key) float64 {
	var direction float64
	if ebiten.IsKeyPressed(positive) {
		direction++
	}
	if ebiten.IsKeyPressed(negative) {
		direction--
	}
	return direction
}

func (demo *rangeGame) Update() error {
	pressed := inpututil.IsKeyJustPressed
	if pressed(ebiten.KeyEscape) || pressed(ebiten.KeyCapsLock) {
		return ebiten.Termination
	}
	if pressed(ebiten.KeyQ) {
		demo.rangeState.CycleWeapon(-1)
	}
	if pressed(ebiten.KeyE) {
		demo.rangeState.CycleWeapon(1)
	}
	if pressed(ebiten.KeyA) {
		demo.rangeState.AdjustPower(1)
	}
	if pressed(ebiten.KeyS) {
		demo.rangeState.AdjustPower(-1)
	}
	if pressed(ebiten.KeyT) {
		demo.rangeState.Targets = !demo.rangeState.Targets
	}
	demo.rangeState.Step(sim.Input{
		MoveX: keyAxis(ebiten.KeyArrowRight, ebiten.KeyArrowLeft),
		MoveY: keyAxis(ebiten.KeyArrowDown, ebiten.KeyArrowUp),
		Fire:  ebiten.IsKeyPressed(ebiten.KeySpace) || ebiten.IsKeyPressed(ebiten.KeyEnter),
	})
	return nil
}

func (demo *rangeGame) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{12, 18, 32, 255})
	grid := color.RGBA{23, 33, 49, 255}
	for column := 0; column < sim.Width; column += 32 {
		vector.FillRect(screen, float32(column), 0, 1, sim.Height, grid, false)
	}
	for row := 0; row < sim.Height; row += 32 {
		vector.FillRect(screen, 0, float32(row), sim.Width, 1, grid, false)
	}
	flight := demo.rangeState.Flight
	for _, target := range flight.Enemies {
		stroke := color.RGBA{73, 142, 167, 255}
		if target.Flash > 0 {
			stroke = color.RGBA{255, 199, 111, 255}
		}
		vector.StrokeCircle(screen, float32(target.Pos.Horizontal), float32(target.Pos.Vertical), 14, 2, stroke, true)
	}
	for _, bullet := range flight.Bullets {
		demo.sheet.DrawBullet(screen, bullet)
	}
	demo.sheet.DrawShip(screen, flight.Ship.Rank, flight.Bank, flight.Player, 1)
	sprites.DrawSaberCharge(screen, flight.Player, flight.SaberCharge(), flight.Ticks)
	sprites.DrawSwirlCharge(screen, flight)
	weaponIndex := demo.rangeState.WeaponIndex
	weapon := sim.Weapons[weaponIndex]
	vector.FillRect(screen, 0, 0, sim.Width, 55, color.RGBA{6, 10, 20, 255}, false)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("GUN RANGE    %02d / %02d    %s", weaponIndex+1, sim.WeaponCount, weapon.Name), 12, 7)
	powerLabel := fmt.Sprintf("Power %d", demo.rangeState.Power+1)
	if limit := weapon.MaxPower(); limit >= 0 {
		powerLabel += fmt.Sprintf(" / %d", limit+1)
	}
	switch weapon.Pattern {
	case sim.Saber:
		powerLabel = fmt.Sprintf("Charge %d%% (hold fire, then release)", flight.SaberCharge()/2)
	case sim.SwirlWave:
		powerLabel = fmt.Sprintf("Charge %d%% (hold fire, then release)", flight.SwirlCharge())
	case sim.MassiveOrb:
		powerLabel = fmt.Sprintf("Charge %d%% (hold fire, then release)", flight.MassiveCharge()/2)
	}
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("%s    Target damage %d", powerLabel, demo.rangeState.Damage), 12, 24)
	ebitenutil.DebugPrintAt(screen, "Arrows: steer   Space/Enter: fire   Q/E: gun   A/S: power   T: targets   Esc: quit", 12, 40)
}

func (demo *rangeGame) Layout(_, _ int) (int, int) { return sim.Width, sim.Height }
