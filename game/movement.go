package game

// The adventurer's body is smaller than the sprite's frame. These are how far it
// reaches from the middle of its feet at medium size, whichever way it faces.
const (
	bodyLeft  = 10
	bodyRight = 11
	bodyUp    = 23
)

// Walk moves the adventurer one tick in dir, stopping at the screen edges.
// If walking is false the adventurer stands still.
func (p *Player) Walk(dir Dir, walking bool) {
	p.moving = walking
	if !walking {
		return
	}

	speed := p.adventurer.Speed
	switch dir {
	case DirUp:
		p.y -= speed
	case DirRight:
		p.x += speed
		p.facing = DirRight
	case DirDown:
		p.y += speed
	case DirLeft:
		p.x -= speed
		p.facing = DirLeft
	}
	// Up and down keep the last facing, as the sheet only has side-on art.

	// The frame may hang over the screen edge by its empty margin, but the body
	// stays on screen.
	const feetX, feetY = bodyWidth / 2, spriteSize
	scale := p.adventurer.Size.scale()
	p.x = min(max(p.x, bodyLeft*scale-feetX), screenWidth-bodyRight*scale-feetX)
	p.y = min(max(p.y, bodyUp*scale-feetY), screenHeight-feetY)
}
