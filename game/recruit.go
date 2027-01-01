package game

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"strings"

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

// recruits reports whether the units in the queue come in during this phase. They can be queued in any.
func (p Phase) recruits() bool {
	return p == PhaseMain || p == PhaseSecond
}

// queueMax is how many units can be in the queue.
const queueMax = 9

// queued is a unit in the queue.
type queued struct {
	name string
	// command is what it does once it has come in.
	command Command
}

func (q queued) String() string {
	switch {
	case q.command == CommandMarch:
		return q.name
	case q.command.follows():
		return q.name + " (follow)"
	}
	return q.name + " (stop)"
}

// nextNewCommand goes on to the next choice of what the units queued from now on do once they have come in.
func (g *Game) nextNewCommand() {
	switch g.newCommand {
	case CommandMarch:
		g.newCommand = CommandFollowBehind
	case CommandFollowBehind:
		g.newCommand = CommandStop
	default:
		g.newCommand = CommandMarch
	}
}

// newCommandLabel tells in the panel what units queued from now on will do.
func (g *Game) newCommandLabel() string {
	switch g.newCommand {
	case CommandMarch:
		return "New: March"
	case CommandStop:
		return "New: Stop"
	}
	return "New: Follow"
}

// queueUnit puts one more unit in the queue, if there is room in it.
func (g *Game) queueUnit(name string) {
	g.pick = name
	if len(g.queue) < queueMax {
		g.queue = append(g.queue, queued{name, g.newCommand})
	}
}

// unqueue takes the unit that was queued last out of the queue.
func (g *Game) unqueue() {
	if n := len(g.queue); n > 0 {
		g.queue = g.queue[:n-1]
	}
}

// inQueue returns how many units of a kind are in the queue.
func (g *Game) inQueue(name string) int {
	n := 0
	for _, q := range g.queue {
		if q.name == name {
			n++
		}
	}
	return n
}

// nextRecruit reports whether the first unit in the queue can come in now, with what to tell the
// player.
func (g *Game) nextRecruit() (message string, ok bool) {
	if len(g.queue) == 0 {
		return "Recruit (Shift queues the outlined):", false
	}
	unit := g.entities.units[g.queue[0].name]
	unit.crowd = g.crowd
	switch {
	case g.start == nil:
		return "Queued: click a starting position", false
	case !g.phases.current.recruits():
		return "Queued units come in a main phase", false
	case !g.crowd.canAdd(unit.Size):
		return fmt.Sprintf("Queue waits: at the cap of %d", friendlyCap), false
	case !unit.fits(*g.start):
		return "Queue waits: starting position full", false
	}
	return "Queued units are coming in", true
}

// recruitQueued puts units from the queue in the adventurer's armies, on the active starting
// position, for as long as the rules allow. They keep their order, so one that has to wait holds up those
// behind it. New units can't move until the next standby phase is over.
func (g *Game) recruitQueued() {
	for {
		if _, ok := g.nextRecruit(); !ok {
			return
		}
		next := g.queue[0]
		u := NewUnit(g.entities.units[next.name], *g.start)
		g.queue = g.queue[1:]
		u.waiting = true
		u.tilesLeft = 0
		g.addUnit(u)
		command := next.command
		if command.follows() {
			command = g.player.formation
		}
		// Those who were to follow don't march off if there is no room for them.
		g.player.enlist(u, command, CommandStop)
	}
}

// queueLine lists the units in the queue, as many as fit below the map.
func (g *Game) queueLine() string {
	if len(g.queue) == 0 {
		return "Queue: empty"
	}
	most := (g.levels.current.board.pixels().X - 10) / charWidth
	names := make([]string, len(g.queue))
	for i, q := range g.queue {
		names[i] = q.String()
	}
	line := "Queue: " + strings.Join(names, ", ")
	for shown := len(g.queue) - 1; len(line) > most && shown >= 0; shown-- {
		line = fmt.Sprintf("Queue: %s +%d more", strings.Join(names[:shown], ", "), len(g.queue)-shown)
	}
	return line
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
// position, and the armies to choose from for a swap.
func (g *Game) drawSelected(screen *ebiten.Image) {
	if g.selected != nil {
		outlineTile(screen, *g.selected, 2, selectedColor)
	}
	if g.choosing {
		for _, army := range g.player.swapPartners() {
			outlineTile(screen, army.units[0].to, 1, startColor)
		}
	}
}

// outlineTile draws a line around a tile, inside it by some pixels.
func outlineTile(screen *ebiten.Image, p image.Point, inside float32, c color.Color) {
	// A line is drawn half to each side, so this is through the middle of the pixels.
	inside += 0.5
	x, y := float32(p.X*tileSize)+inside, float32(p.Y*tileSize)+inside
	vector.StrokeRect(screen, x, y, tileSize-2*inside, tileSize-2*inside, 1, c, false)
}
