package game

import "image"

// An entity's body is smaller than the sprite's frame. These are how far it
// reaches from the middle of its feet at medium size, whichever way it faces.
const (
	bodyLeft  = 10
	bodyRight = 11
	bodyUp    = 23
)

// Walk moves the adventurer one tick in dir, stopping at the screen edges, in front of
// enemies and at tiles that can't be crossed, such as a house. A full tile doesn't stop it, as
// it takes up no space. If walking is false or it has fallen, the adventurer stands still. Unlike units, it can move
// in every phase, as far as the player likes.
func (a *Adventurer) Walk(dir Dir, walking bool) {
	a.moving = walking && a.healthLeft() > 0
	if !a.moving {
		return
	}

	a.heading = dir
	speed := a.Speed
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
	scale := a.scale()
	edge := image.Pt(mapWidth, mapHeight).Mul(tileSize)
	if a.crowd != nil {
		edge = a.crowd.board.pixels()
	}
	a.x = min(max(a.x, bodyLeft*scale-feetX), float64(edge.X)-bodyRight*scale-feetX)
	a.y = min(max(a.y, bodyUp*scale-feetY), float64(edge.Y)-feetY)

	if a.tile() != tile && !a.canEnter(a.tile(), tile) {
		a.x, a.y = x, y
		a.moving = false
	}
}

// canEnter reports whether the adventurer can walk onto p from the tile next to it.
func (a *Adventurer) canEnter(p, from image.Point) bool {
	if a.crowd == nil {
		return true
	}
	if a.crowd.enemyOn(p) {
		return false
	}
	// The adventurer keeps its place when the map changes, which can put it inside a house. It
	// has to be able to walk out.
	board := a.crowd.board
	return board.Traversable(p) || !board.Traversable(from)
}
