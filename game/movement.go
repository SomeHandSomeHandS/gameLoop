package game

import "math"

// An entity's body is smaller than the sprite's frame. These are how far it
// reaches from the middle of its feet at medium size, whichever way it faces.
const (
	bodyLeft  = 10
	bodyRight = 11
	bodyUp    = 23
)

// Walk moves the adventurer one tick in dir, stopping at the screen edges
// and in front of full tiles.
// If walking is false or it has no tiles left, the adventurer stands still.
func (a *Adventurer) Walk(dir Dir, walking bool) {
	a.moving = walking && a.tilesLeft > 0
	a.waiting = false
	if !a.moving {
		return
	}

	a.heading = dir
	speed := min(a.Speed, a.tilesLeft*tileSize)
	x, y, tile := a.x, a.y, a.tile()
	switch dir {
	case DirUp:
		a.y -= speed
	case DirRight:
		a.x += speed
		a.facing = DirRight
	case DirDown:
		a.y += speed
	case DirLeft:
		a.x -= speed
		a.facing = DirLeft
	}
	// Up and down keep the last facing, as the sheet only has side-on art.

	// The frame may hang over the screen edge by its empty margin, but the body
	// stays on screen.
	const feetX, feetY = bodyWidth / 2, spriteSize
	scale := a.Size.scale()
	a.x = min(max(a.x, bodyLeft*scale-feetX), screenWidth-bodyRight*scale-feetX)
	a.y = min(max(a.y, bodyUp*scale-feetY), screenHeight-feetY)

	if a.tile() != tile && !a.fits(a.tile()) {
		// The army can make room on a full tile, but not on an enemy's.
		a.waiting = !a.crowd.enemyOn(a.tile())
		a.x, a.y = x, y
		a.moving = false
	}
	a.tilesLeft -= (math.Abs(a.x-x) + math.Abs(a.y-y)) / tileSize
}
