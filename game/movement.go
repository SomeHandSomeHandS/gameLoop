package game

// walkSpeed is how far the adventurer moves per tick, in screen pixels.
const walkSpeed = 1.5

// step returns the position one tick of walking in dir from x, y. The result
// is kept between 0 and maxX, maxY so the character stays on screen.
func step(x, y float64, dir Dir, maxX, maxY float64) (float64, float64) {
	switch dir {
	case DirUp:
		y -= walkSpeed
	case DirRight:
		x += walkSpeed
	case DirDown:
		y += walkSpeed
	case DirLeft:
		x -= walkSpeed
	}
	return min(max(x, 0), maxX), min(max(y, 0), maxY)
}
