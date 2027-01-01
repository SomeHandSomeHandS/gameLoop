package game

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	// windowScale is how many times the game's size its window is, if the monitor is big enough.
	windowScale = 2

	// windowMargin is how much of the monitor's height is left for the window's title and the
	// system's bars.
	windowMargin = 100
)

// screenSize returns the size of the whole game: the map with the queue below it, and the panel on
// the right. It is different for every size of map.
func (g *Game) screenSize() image.Point {
	board := g.levels.current.board.pixels()
	return image.Pt(board.X+panelWidth, max(board.Y+queueHeight, panelHeight))
}

// FitWindow makes the window as big as the current map needs.
func (g *Game) FitWindow() {
	var monitor image.Point
	if m := ebiten.Monitor(); m != nil {
		monitor = image.Pt(m.Size())
	}
	size := windowSize(g.screenSize(), monitor)
	ebiten.SetWindowSize(size.X, size.Y)
}

// windowSize returns how big to make the window for a screen on a monitor: windowScale times the
// screen, or less if that doesn't fit. A monitor without a size counts as big enough.
func windowSize(screen, monitor image.Point) image.Point {
	scale := float64(windowScale)
	if monitor.X > 0 && monitor.Y > windowMargin {
		scale = min(scale, float64(monitor.X)/float64(screen.X), float64(monitor.Y-windowMargin)/float64(screen.Y))
	}
	return image.Pt(int(float64(screen.X)*scale), int(float64(screen.Y)*scale))
}
