package sprites

import "image/color"

// taurusTint reproduces WeaponAngle's two ten-step color gradients.
func taurusTint(power, shade int) color.RGBA {
	level := power + 1
	start := [3]int{255 - level*13, 90 + level*2, 20 + level*6}
	end := [3]int{start[0] - level*11, start[1] + level*8, start[2] + level*19}
	if shade >= 10 {
		start, end = end, start
		shade -= 10
	}
	mix := func(first, last int) uint8 { return uint8((first*(10-shade) + last*shade + 5) / 10) }
	return color.RGBA{mix(start[0], end[0]), mix(start[1], end[1]), mix(start[2], end[2]), 255}
}
