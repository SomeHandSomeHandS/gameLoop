package game

import (
	"image"
	"image/color"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
)

// pursuit is how an attached army is getting on with following its adventurer.
type pursuit int

const (
	// pursuitWith is while the army is with the adventurer, or detached.
	pursuitWith pursuit = iota
	pursuitCatchingUp
	// pursuitCutOff is while there is no way along the path to a place next to the adventurer.
	pursuitCutOff
)

// pursuit returns how the army is getting on, and the unit that is the furthest behind. route is
// the way to the level's end points.
func (a *Army) pursuit(route *Route) (pursuit, *Unit) {
	if !a.attached() || len(a.units) == 0 {
		return pursuitWith, nil
	}
	path := a.passable(route)
	foes := a.leader.crowd.foesNextTo([]occupant{a.leader})
	start, dir, ok := a.lineStart(path)
	// The adventurer can also walk next to the path, with the army on it.
	cutOff := !ok || tilesApart(start, a.leader.tile()) > 1
	way := path.To(start)
	places := a.lineUp(a.units, start, dir, path)

	var last *Unit
	lastSteps, behind := 0, false
	for _, u := range a.units {
		steps := way.stepsOut(u.to)
		if last == nil || steps == unreachable && lastSteps != unreachable || lastSteps != unreachable && steps > lastSteps {
			last, lastSteps = u, steps
		}
		if slices.ContainsFunc(foes, func(e *Enemy) bool { return e.touches(u.to) }) {
			// It has left the line to fight at the adventurer's side.
			continue
		}
		// A unit is still in line while the adventurer is a tile ahead or turns around.
		inLine := steps != unreachable && steps <= len(a.units)+1
		if place, ok := places[u]; ok && !inLine {
			toPlace := path.To(place).stepsOut(u.to)
			inLine = toPlace != unreachable && toPlace <= 1
		}
		behind = behind || cutOff || !inLine
	}
	switch {
	case !behind:
		return pursuitWith, last
	case cutOff || lastSteps == unreachable:
		return pursuitCutOff, last
	}
	return pursuitCatchingUp, last
}

// These are the signs over an army that isn't with its adventurer, one character for each pixel:
// o is the outline, . is the fill and # is the symbol.
var (
	// catchingUpArt has two arrows that point the way to the adventurer.
	catchingUpArt = []string{
		"..ooooooooooo..",
		".o...........o.",
		"o..##...##....o",
		"o...##...##...o",
		"o....##...##..o",
		"o.....##...##.o",
		"o....##...##..o",
		"o...##...##...o",
		"o..##...##....o",
		".o...........o.",
		"..oooo...oooo..",
		"......o.o......",
		".......o.......",
	}
	// cutOffArt has a cross.
	cutOffArt = []string{
		"..ooooooooooo..",
		".o...........o.",
		"o..##.....##..o",
		"o..###...###..o",
		"o...###.###...o",
		"o....#####....o",
		"o.....###.....o",
		"o....#####....o",
		"o...###.###...o",
		"o..###...###..o",
		"o..##.....##..o",
		".o...........o.",
		"..oooo...oooo..",
		"......o.o......",
		".......o.......",
	}

	catchingUpImage = newSignImage(catchingUpArt, color.RGBA{R: 255, G: 225, B: 90, A: 255}, color.RGBA{R: 20, G: 90, B: 40, A: 255})
	cutOffImage     = newSignImage(cutOffArt, color.RGBA{R: 215, G: 35, B: 35, A: 255}, color.RGBA{R: 255, G: 255, B: 255, A: 255})
)

// newSignImage draws art. Fill outside the outline is left out.
func newSignImage(art []string, fill, symbol color.Color) *ebiten.Image {
	img := image.NewRGBA(image.Rect(0, 0, len(art[0]), len(art)))
	for y, row := range art {
		for x, pixel := range row {
			switch {
			case pixel == 'o':
				img.Set(x, y, color.RGBA{R: 30, G: 30, B: 50, A: 255})
			case pixel == '#':
				img.Set(x, y, symbol)
			case slices.Contains([]byte(row[:x]), 'o') && slices.Contains([]byte(row[x:]), 'o'):
				img.Set(x, y, fill)
			}
		}
	}
	return ebiten.NewImageFromImage(img)
}

// anyoneAbove reports whether someone stands on one of the two tiles above p, which is as high as
// a sign over a medium unit there reaches.
func (c *Crowd) anyoneAbove(p image.Point) bool {
	return slices.ContainsFunc(c.members, func(m occupant) bool {
		return slices.ContainsFunc(standingTiles(m), func(q image.Point) bool {
			return q.X == p.X && q.Y < p.Y && q.Y >= p.Y-2
		})
	})
}

// drawPursuit shows a sign over the last unit of the attached army while it is catching up with
// the adventurer, and another one while it can't get there.
func (g *Game) drawPursuit(screen *ebiten.Image) {
	army := g.player.attached()
	if army == nil {
		return
	}
	state, last := army.pursuit(g.route)
	if state == pursuitWith {
		return
	}
	img := catchingUpImage
	if state == pursuitCutOff {
		img = cutOffImage
	}

	size := img.Bounds().Size()
	x, _ := last.drawnFeet()
	heroX, _ := g.player.drawnFeet()
	op := &ebiten.DrawImageOptions{}
	if state == pursuitCatchingUp && heroX < x {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(float64(size.X), 0)
	}
	left, top := int(x)-size.X/2, int(last.healthBarTop())-size.Y
	if g.crowd.anyoneAbove(last.to) {
		// It would cover them, so it goes to the left instead.
		left, top = int(x)-tileSize/2-size.X, top+tileSize
	}
	// The sign stays on the map at its edges.
	left, top = min(max(left, 0), boardWidth-size.X), max(top, 0)
	op.GeoM.Translate(float64(left), float64(top))
	screen.DrawImage(img, op)
}
