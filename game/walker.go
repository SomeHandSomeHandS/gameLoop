package game

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

// These place a sprite's frame so that its feet stand in the middle of a tile.
const (
	walkerOffsetX = tileSize/2 - bodyWidth/2
	walkerOffsetY = tileSize*3/4 - spriteSize
)

// Walker is a sprite that follows a Route by itself.
type Walker struct {
	// sprite holds the walker's adventurer, position and animation.
	sprite *Player

	// from is the tile last stood on, and to is the one being walked to. They are
	// the same when the walker is standing on a tile.
	from, to image.Point
	heading  Dir
}

// NewWalker places an adventurer on a tile as a walker.
func NewWalker(adventurer Adventurer, tile image.Point) *Walker {
	x, y := walkerPosition(tile)
	return &Walker{sprite: NewPlayer(adventurer, x, y), from: tile, to: tile, heading: DirRight}
}

// NewWalkers places one walker on each start point, all the same adventurer.
func NewWalkers(adventurer Adventurer, starts []image.Point) []*Walker {
	walkers := make([]*Walker, len(starts))
	for i, start := range starts {
		walkers[i] = NewWalker(adventurer, start)
	}
	return walkers
}

// Update moves the walker one tick along the route. It looks up the way again at
// every tile, so it follows any change to the route. It waits where it is at an
// end point or when there is no way through, and sets off again if that changes.
func (w *Walker) Update(route *Route) {
	if route.Blocked(w.to) && !route.Blocked(w.from) {
		// The tile ahead was blocked mid-step, so turn back.
		w.from, w.to = w.to, w.from
	}

	x, y := walkerPosition(w.to)
	if w.sprite.x == x && w.sprite.y == y {
		w.from = w.to
		dir, ok := route.Next(w.to, w.heading)
		w.sprite.moving = ok
		if !ok {
			return
		}
		w.heading = dir
		w.to = w.to.Add(dirSteps[dir])
		x, y = walkerPosition(w.to)
	}

	if x > w.sprite.x {
		w.sprite.facing = DirRight
	} else if x < w.sprite.x {
		w.sprite.facing = DirLeft
	}
	speed := w.sprite.adventurer.Speed
	w.sprite.x = approach(w.sprite.x, x, speed)
	w.sprite.y = approach(w.sprite.y, y, speed)
}

// Animate advances the walker's animation by one tick.
func (w *Walker) Animate() {
	w.sprite.Update()
}

// Draw draws the walker on the screen.
func (w *Walker) Draw(screen *ebiten.Image) {
	w.sprite.Draw(screen)
}

// walkerPosition returns where to draw a sprite's frame for it to stand on tile.
func walkerPosition(tile image.Point) (x, y float64) {
	return float64(tile.X*tileSize + walkerOffsetX), float64(tile.Y*tileSize + walkerOffsetY)
}

// approach moves from towards to by up to speed.
func approach(from, to, speed float64) float64 {
	return min(max(to, from-speed), from+speed)
}
