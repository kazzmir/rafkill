package sim

// WorldWidth is independent of the fixed-width display. Normal, Hard and Ace
// use the original 1.5-screen-wide battlefield.
func (flight *Flight) WorldWidth() int {
	if flight.Ship.Difficulty >= WideFieldDifficulty {
		return Width * 3 / 2
	}
	return Width
}

func (flight *Flight) CameraLeft() int { return int(flight.cameraLeft) }

func (flight *Flight) followPlayer() {
	const scrollMargin = 210
	left := flight.Player.Horizontal - scrollMargin
	right := flight.Player.Horizontal - (Width - scrollMargin)
	flight.cameraLeft = clamp(flight.cameraLeft, right, left)
	flight.cameraLeft = clamp(flight.cameraLeft, 0, float64(flight.WorldWidth()-Width))
}
