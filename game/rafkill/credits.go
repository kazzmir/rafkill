package main

import (
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/rafkill/game/rafkill/internal/sim"
	"github.com/kazzmir/rafkill/lib/coroutine"
)

var creditLines = [...]string{
	"Rafkill",
	"Programming Jon Rafkind",
	"Design Jon Rafkind",
	"Art Jon Rafkind",
	"Art Elton Fry",
	"Sound Jon Rafkind",
}

const creditDepth = 550
const creditTunnelInterval = 2 // Update the starfield at 30 Hz; text still runs at 60 Hz.

type creditStar struct {
	centerX, centerY, offsetX, offsetY int
	depth, tail                        int
}

func (star creditStar) project(depth int) (int, int) {
	return star.centerX + 1000*star.offsetX/depth, star.centerY + 1000*star.offsetY/depth
}

type creditScene struct {
	rng                                 *rand.Rand
	stars                               []creditStar
	centerX, centerY                    float64
	angle, spiral, radius, wantedRadius int
	bright, dark                        [3]int
	brightGoal, darkGoal                [3]int
	shades                              [60]color.RGBA
	tunnelTicks                         int
	textY, shade                        int
}

func newCreditScene(seed uint64) *creditScene {
	rng := rand.New(rand.NewPCG(seed, seed^0x4c2192))
	scene := &creditScene{rng: rng, centerX: float64(rng.IntN(sim.Width)), centerY: float64(rng.IntN(sim.Height)), angle: rng.IntN(360), radius: 25 + rng.IntN(20), textY: sim.Height - 20, shade: -1}
	scene.wantedRadius = scene.radius
	scene.bright = scene.randomRGB(0, 255)
	scene.dark = scene.randomRGB(0, 255)
	var textColors [5][3]int
	for index := range textColors {
		textColors[index] = scene.randomRGB(127, 254)
	}
	for index := range scene.shades {
		band, step := index/12, index%12
		scene.shades[index] = mixCreditColor(textColors[band], textColors[(band+1)%len(textColors)], step, 12)
	}
	for range 40 {
		scene.updateTunnel()
	}
	return scene
}

func (scene *creditScene) randomRGB(low, high int) [3]int {
	return [3]int{low + scene.rng.IntN(high-low), low + scene.rng.IntN(high-low), low + scene.rng.IntN(high-low)}
}

func mixCreditColor(first, last [3]int, step, length int) color.RGBA {
	mix := func(channel int) uint8 {
		return uint8((first[channel]*(length-step) + last[channel]*step + length/2) / length)
	}
	return color.RGBA{mix(0), mix(1), mix(2), 255}
}

func (scene *creditScene) updateColor(current, goal *[3]int, low, high int) {
	for channel, value := range current {
		target := goal[channel]
		if value == target {
			target = low + scene.rng.IntN(high-low)
			if scene.rng.IntN(8) == 0 {
				target = 0
			}
			goal[channel] = target
		}
		current[channel] += max(-2, min(2, target-value))
	}
}

func (scene *creditScene) updateTunnel() {
	rng := scene.rng
	if scene.spiral > 0 {
		scene.angle += 15
		scene.spiral--
	} else {
		scene.angle += rng.IntN(30) - 15
		if rng.IntN(20) == 0 {
			scene.angle = rng.IntN(360)
		}
	}
	if rng.IntN(120) == 0 {
		scene.spiral = 35 + rng.IntN(30)
	}
	if scene.centerX < 20 || scene.centerY < 20 || scene.centerX > sim.Width-20 || scene.centerY > sim.Height-20 {
		scene.angle = int(math.Atan2(scene.centerY-sim.Height/2, sim.Width/2-scene.centerX) * 180 / math.Pi)
	}
	scene.angle = (scene.angle + 360) % 360
	direction := float64(scene.angle) * math.Pi / 180
	scene.centerX += math.Cos(direction) * 9.3
	scene.centerY -= math.Sin(direction) * 9.3
	if rng.IntN(20) == 0 {
		scene.wantedRadius = 5 + rng.IntN(40)
	}
	scene.radius += max(-1, min(1, scene.wantedRadius-scene.radius))
	alive := scene.stars[:0]
	for _, star := range scene.stars {
		star.depth -= 9
		if star.depth <= star.tail {
			continue
		}
		frontX, frontY := star.project(star.depth - star.tail)
		if frontX <= 0 || frontX >= sim.Width || frontY <= 0 || frontY >= sim.Height {
			continue
		}
		alive = append(alive, star)
	}
	for range 60 {
		angle := float64(rng.IntN(360)) * math.Pi / 180
		alive = append(alive, creditStar{int(scene.centerX), int(scene.centerY), int(math.Cos(angle) * float64(scene.radius)), int(-math.Sin(angle) * float64(scene.radius)), creditDepth - 9, 4 + rng.IntN(6)})
	}
	scene.stars = alive
	scene.updateColor(&scene.bright, &scene.brightGoal, 180, 255)
	scene.updateColor(&scene.dark, &scene.darkGoal, 30, 115)
}

func (scene *creditScene) step() {
	scene.tunnelTicks++
	if scene.tunnelTicks%creditTunnelInterval == 0 {
		scene.updateTunnel()
	}
	scene.textY = max(100, scene.textY-4)
	if scene.textY == 100 {
		scene.shade = (scene.shade + 1) % len(scene.shades)
	}
}

func (scene *creditScene) draw(dst *ebiten.Image, font menuFont) {
	dst.Fill(color.Black)
	var palette [30]color.RGBA
	for index := range palette {
		palette[index] = mixCreditColor(scene.bright, scene.dark, index, len(palette))
	}
	for _, star := range scene.stars {
		startX, startY := star.project(star.depth)
		endX, endY := star.project(star.depth - star.tail)
		ink := palette[star.depth*(len(palette)-1)/creditDepth]
		if startX == endX && startY == endY {
			rect(dst, float32(startX), float32(startY), 1, 1, ink)
		} else {
			vector.StrokeLine(dst, float32(startX), float32(startY), float32(endX), float32(endY), 1, ink, false)
		}
	}
	ink := color.RGBA{255, 255, 255, 255}
	if scene.shade >= 0 {
		ink = scene.shades[scene.shade]
	}
	for index, line := range creditLines {
		font.draw(dst, line, 100, float64(scene.textY+index*30), 1, ink)
	}
}

func (session *game) credits(yield coroutine.YieldFunc) error {
	scene := newCreditScene(rand.Uint64())
	session.draw = func(dst *ebiten.Image) { scene.draw(dst, session.art.menuFont) }
	for {
		if err := yield(); err != nil {
			return err
		}
		if escapePressed() || pressed(ebiten.KeySpace) {
			return nil
		}
		scene.step()
	}
}
