package game

import (
	"fmt"
	"image"
	"image/color"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// toggleStart turns the starting position on tile on or off. Turning one on turns any other
// off. It does nothing on other tiles.
func (g *Game) toggleStart(tile image.Point) {
	switch {
	case !slices.Contains(g.levels.current.Starts, tile):
	case g.startActive(tile):
		g.start = nil
	default:
		g.start = &tile
	}
}

// startActive reports whether tile is the active starting position.
func (g *Game) startActive(tile image.Point) bool {
	return g.start != nil && *g.start == tile
}

// canRecruitNew reports whether a new unit can come in now, with what to tell the player.
func (g *Game) canRecruitNew() (message string, ok bool) {
	unit := g.entities.units[startUnit]
	unit.crowd = g.crowd
	switch {
	case g.start == nil:
		return "To recruit, click a starting position", false
	case g.phases.current != PhaseMain && g.phases.current != PhaseSecond:
		return "Recruit in Main or Second main", false
	case !g.crowd.canAdd(unit.Size):
		return fmt.Sprintf("Can't recruit: at the cap of %d", friendlyCap), false
	case !unit.fits(*g.start):
		return "Can't recruit: starting position full", false
	}
	return "Press Shift to recruit", true
}

// recruitNew puts a new unit of the adventurer's army on the active starting position, if the
// rules allow one now. It can't move until the next standby phase is over.
func (g *Game) recruitNew() {
	if _, ok := g.canRecruitNew(); !ok {
		return
	}
	u := NewUnit(g.entities.units[startUnit], *g.start)
	u.waiting = true
	u.tilesLeft = 0
	g.addUnit(u)
	g.player.enlist(u)
}

var (
	startColor    = color.RGBA{R: 250, G: 220, B: 90, A: 255}
	activeColor   = color.RGBA{R: 60, G: 230, B: 90, A: 255}
	selectedColor = color.RGBA{R: 255, G: 255, B: 255, A: 255}
)

// drawStarts outlines the starting positions, and fills in the active one.
func (g *Game) drawStarts(screen *ebiten.Image) {
	for _, p := range g.levels.current.Starts {
		c := startColor
		if g.startActive(p) {
			c = activeColor
			fill := color.NRGBA{R: c.R, G: c.G, B: c.B, A: 120}
			vector.FillRect(screen, float32(p.X*tileSize), float32(p.Y*tileSize), tileSize, tileSize, fill, false)
		}
		outlineTile(screen, p, 1, c)
	}
}

// drawSelected outlines the tile that the panel tells about, inside the line of a starting
// position.
func (g *Game) drawSelected(screen *ebiten.Image) {
	if g.selected != nil {
		outlineTile(screen, *g.selected, 2, selectedColor)
	}
}

// outlineTile draws a line around a tile, inside it by some pixels.
func outlineTile(screen *ebiten.Image, p image.Point, inside float32, c color.Color) {
	// A line is drawn half to each side, so this is through the middle of the pixels.
	inside += 0.5
	x, y := float32(p.X*tileSize)+inside, float32(p.Y*tileSize)+inside
	vector.StrokeRect(screen, x, y, tileSize-2*inside, tileSize-2*inside, 1, c, false)
}
