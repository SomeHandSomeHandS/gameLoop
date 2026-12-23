package game

// walkSpeed is how far the adventurer moves per tick, in screen pixels.
const walkSpeed = 1.5

// The adventurer's body is smaller than the sprite's frame, so the frame may
// hang over the screen edge by its empty margin. These limits keep the body on
// screen whichever way it faces.
const (
	playerMinX = -4
	playerMaxX = screenWidth - 25
	playerMinY = -9
	playerMaxY = screenHeight - 32
)

// Walk moves the adventurer one tick in dir, stopping at the screen edges.
// If walking is false the adventurer stands still.
func (p *Player) Walk(dir Dir, walking bool) {
	p.moving = walking
	if !walking {
		return
	}

	switch dir {
	case DirUp:
		p.y -= walkSpeed
	case DirRight:
		p.x += walkSpeed
		p.facing = DirRight
	case DirDown:
		p.y += walkSpeed
	case DirLeft:
		p.x -= walkSpeed
		p.facing = DirLeft
	}
	// Up and down keep the last facing, as the sheet only has side-on art.

	p.x = min(max(p.x, playerMinX), playerMaxX)
	p.y = min(max(p.y, playerMinY), playerMaxY)
}
