package game

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	// glowTicks is how long the glow around occupied tiles takes to get brighter and
	// dimmer once.
	glowTicks = 180

	// glowReach is how many pixels the glow reaches out of the tile at its brightest.
	glowReach = 9

	// glowDim and glowBright are how opaque the outline is at its dimmest and brightest.
	glowDim    = 0.35
	glowBright = 1
)

var (
	friendlyTileColor = color.NRGBA{R: 70, G: 140, B: 255, A: 255}
	enemyTileColor    = color.NRGBA{R: 255, G: 30, B: 30, A: 255}
)

// occupiedColors returns the color to outline each tile with that someone stands on or is
// walking to. Those who have fallen don't count.
func (c *Crowd) occupiedColors() map[image.Point]color.NRGBA {
	colors := map[image.Point]color.NRGBA{}
	for _, m := range c.members {
		if m.entity().shownHealth() <= 0 {
			continue
		}
		if _, ok := m.(*Enemy); ok {
			colors[m.standsOn()] = enemyTileColor
		} else {
			colors[m.standsOn()] = friendlyTileColor
		}
	}
	return colors
}

// glowAt returns how opaque the glow is at a tick, by how many pixels out of the tile it is.
// The first one is the outline itself. As it gets brighter it also reaches further.
func glowAt(tick int) [glowReach + 1]float64 {
	// phase goes from 0 at the dimmest to 1 at the brightest and back.
	phase := (1 - math.Cos(2*math.Pi*float64(tick)/glowTicks)) / 2
	outline := glowDim + (glowBright-glowDim)*phase
	glow := [glowReach + 1]float64{outline}
	for i := 1; i <= glowReach; i++ {
		// Weaker than the outline, so that this stays the clearest line.
		glow[i] = 0.8 * outline * max(0, 1-float64(i)/(1+glowReach*phase))
	}
	return glow
}

// drawOccupied draws a glowing outline around the tiles that have someone on them, to show
// whose they are.
func (g *Game) drawOccupied(screen *ebiten.Image) {
	colors := g.crowd.occupiedColors()
	glow := glowAt(g.glowTick)
	// Always in the same order, so that glows that overlap don't flicker.
	for i := range tilesPerLayer {
		p := tileAt(i)
		c, ok := colors[p]
		if !ok {
			continue
		}
		for out, opacity := range glow {
			c.A = uint8(math.Round(255 * opacity))
			outlineTile(screen, p, -float32(out), c)
		}
	}
}
