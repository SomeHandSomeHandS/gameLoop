package game

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// The panel is next to the map. Places in it are counted from its own top left corner, because how
// far to the right it is depends on the map.
const (
	panelWidth  = 240
	panelHeight = 255
)

const (
	// charWidth is the width of a character that DebugPrint draws.
	charWidth  = 6
	panelLine  = 11
	panelLeft  = 5
	panelChars = (panelWidth - 10) / charWidth

	// These are the tops of the parts of the panel.
	phaseTop   = 0
	barTop     = 27
	armyTop    = 31
	tileTop    = 87
	battleTop  = 131
	recruitTop = 197
	unitsTop   = 211
	buttonsTop = unitsTop + buttonHeight + buttonGap

	buttonHeight = 13
	buttonGap    = 2

	// queueHeight is how high the line with the queue below the map is.
	queueHeight = buttonHeight + buttonGap

	// The button to attach or detach the active army is to the right of the army's second line.
	attachWidth = 62
	attachLeft  = panelWidth - 5 - attachWidth
	attachTop   = armyTop + panelLine

	// The buttons to rotate it are below that, to the right of its units.
	rotateWidth = 88
	rotateLeft  = panelWidth - 5 - rotateWidth
	rotateTop   = attachTop + buttonHeight + buttonGap

	// The buttons to pause and skip the phase are to the right of the phase's second line.
	skipWidth  = 42
	skipLeft   = panelWidth - 5 - skipWidth
	pauseWidth = 52
	pauseLeft  = skipLeft - buttonGap - pauseWidth
	pauseTop   = phaseTop + panelLine + 1
)

// button is a part of the panel to click. Those with a key in their label do the same as the key.
type button struct {
	label string
	// labelNow replaces label, if it isn't nil, with one that is no longer.
	labelNow func(g *Game) string
	// area is where it is in the panel.
	area image.Rectangle
	// press adds to the orders for this tick, or does something else.
	press func(g *Game, o *Orders)
	// enabled reports whether pressing it does anything now.
	enabled func(g *Game) bool
	// chosen reports whether to show it as the current choice. It can be nil.
	chosen func(g *Game) bool
}

// newButtons returns all the buttons, with one for each kind of unit to recruit.
func newButtons(recruits []string) []button {
	units := []button{{
		label:    "New: Follow",
		labelNow: (*Game).newCommandLabel,
		press:    func(g *Game, _ *Orders) { g.nextNewCommand() },
		enabled:  func(*Game) bool { return true },
	}}
	for _, name := range recruits {
		units = append(units, button{
			// Every button has room for the longest count.
			label: fmt.Sprintf("%s x%d", name, queueMax),
			labelNow: func(g *Game) string {
				if n := g.inQueue(name); n > 0 {
					return fmt.Sprintf("%s x%d", name, n)
				}
				return name
			},
			press:   func(g *Game, _ *Orders) { g.queueUnit(name) },
			enabled: func(g *Game) bool { return len(g.queue) < queueMax },
			// This is the one that Shift queues.
			chosen: func(g *Game) bool { return g.pick == name },
		})
	}
	units = append(units, button{
		label:   "Undo",
		press:   func(g *Game, _ *Orders) { g.unqueue() },
		enabled: func(g *Game) bool { return len(g.queue) > 0 },
	})
	top := []button{
		{
			label:   "R Join",
			press:   func(_ *Game, o *Orders) { o.recruit = true },
			enabled: func(g *Game) bool { return g.phases.current == PhaseStandby },
		},
		{
			label:   "N Next map",
			press:   func(g *Game, _ *Orders) { g.nextLevel() },
			enabled: func(g *Game) bool { return len(g.levels.next) > 0 },
		},
		{
			label: "F Reinforce",
			press: func(_ *Game, o *Orders) { o.reinforce = true },
			enabled: func(g *Game) bool {
				army := g.player.active
				return army != nil && (army.reinforcing || army.hasSpace())
			},
			// It waits for the main phase, and for an army next to it.
			chosen: func(g *Game) bool { return g.player.active != nil && g.player.active.reinforcing },
		},
		{
			label: "G Swap",
			press: func(_ *Game, o *Orders) { o.swap = true },
			enabled: func(g *Game) bool {
				army := g.player.active
				return army != nil && (g.choosing || army.swapWith != nil || len(g.player.swapPartners()) > 0)
			},
			// It waits for the second main phase, or for the player to pick an army.
			chosen: func(g *Game) bool {
				return g.choosing || g.player.active != nil && g.player.active.swapWith != nil
			},
		},
	}
	command := func(label string, c Command) button {
		return button{
			label: label,
			press: func(_ *Game, o *Orders) { o.command, o.commanding = c, true },
			// How to follow is also kept for the first army.
			enabled: func(g *Game) bool { return c.follows() || g.player.active != nil },
			chosen: func(g *Game) bool {
				if g.player.active == nil {
					return g.player.formation == c
				}
				return g.player.active.command == c
			},
		}
	}
	bottom := []button{
		command("1 Behind", CommandFollowBehind),
		command("2 Front", CommandFollowInFront),
		command("3 Stop", CommandStop),
		command("4 March", CommandMarch),
	}
	attach := button{
		label: "T Attach",
		labelNow: func(g *Game) string {
			if army := g.player.active; army != nil && army.attached() {
				return "T Detach"
			}
			return "T Attach"
		},
		area:    image.Rect(attachLeft, attachTop, attachLeft+attachWidth, attachTop+buttonHeight),
		press:   func(_ *Game, o *Orders) { o.toggleAttached = true },
		enabled: func(g *Game) bool { return g.player.active != nil },
	}
	rotate := func(label string, turns, row int) button {
		top := rotateTop + row*(buttonHeight+buttonGap)
		return button{
			label:   label,
			area:    image.Rect(rotateLeft, top, rotateLeft+rotateWidth, top+buttonHeight),
			press:   func(_ *Game, o *Orders) { o.rotate += turns },
			enabled: func(g *Game) bool { return g.player.active != nil && len(g.player.active.units) > 1 },
			// It waits for the end of combat.
			chosen: func(g *Game) bool { return g.player.active != nil && g.player.active.turns*turns > 0 },
		}
	}
	left, right := rotate("Q Rotate left", -1, 0), rotate("E Rotate right", 1, 1)
	pause := button{
		label: "P Pause",
		labelNow: func(g *Game) string {
			if g.phases.paused {
				return "P Resume"
			}
			return "P Pause"
		},
		area:    image.Rect(pauseLeft, pauseTop, pauseLeft+pauseWidth, pauseTop+buttonHeight),
		press:   func(_ *Game, o *Orders) { o.togglePause = true },
		enabled: func(*Game) bool { return true },
		chosen:  func(g *Game) bool { return g.phases.paused },
	}
	skip := button{
		label:   "K Skip",
		area:    image.Rect(skipLeft, pauseTop, skipLeft+skipWidth, pauseTop+buttonHeight),
		press:   func(_ *Game, o *Orders) { o.skip = true },
		enabled: func(*Game) bool { return true },
	}
	return slices.Concat(
		buttonRow(unitsTop, units),
		buttonRow(buttonsTop, top),
		buttonRow(buttonsTop+buttonHeight+buttonGap, bottom),
		[]button{attach, left, right, pause, skip},
	)
}

// buttonRow places buttons next to each other, as wide as the panel together. The space that
// their labels leave is shared evenly.
func buttonRow(top int, row []button) []button {
	free := panelWidth - 2*panelLeft - (len(row)-1)*buttonGap
	for _, b := range row {
		free -= len(b.label) * charWidth
	}
	x := panelLeft
	for i := range row {
		width := len(row[i].label)*charWidth + free/len(row)
		row[i].area = image.Rect(x, top, x+width, top+buttonHeight)
		x += width + buttonGap
	}
	return row
}

// click handles a left click at p. In the panel it presses the button there. On the map it
// selects the tile and the army there, and turns a starting position on or off.
func (g *Game) click(p image.Point, o *Orders) {
	inPanel := p.Sub(g.panelCorner())
	for _, b := range g.buttons {
		if inPanel.In(b.area) && b.enabled(g) {
			b.press(g, o)
		}
	}
	tile := p.Div(tileSize)
	if !g.levels.current.board.contains(tile) {
		return
	}
	if g.choosing {
		g.chooseSwap(tile)
		return
	}
	g.selectArmy(tile)
	g.selected = &tile
	g.toggleStart(tile)
}

// selectArmy makes the adventurer's army on tile the active one. If there are several, clicking
// the tile again goes on to the next. If there is none, the active army stays the same.
func (g *Game) selectArmy(tile image.Point) {
	var here []*Army
	for _, army := range g.player.armies {
		if slices.ContainsFunc(army.units, func(u *Unit) bool { return u.standsOn() == tile }) ||
			army.attached() && g.player.tile() == tile {
			here = append(here, army)
		}
	}
	if len(here) == 0 {
		return
	}
	i := slices.Index(here, g.player.active)
	if i < 0 {
		i = 0
	} else if g.selected != nil && *g.selected == tile {
		i = (i + 1) % len(here)
	}
	g.player.active = here[i]
}

// armyLines tells about the active army, and lists its units with their positions.
func (g *Game) armyLines() []string {
	if g.player.active == nil {
		return []string{"Army: none"}
	}
	lines := g.player.active.lines(g.route)
	if g.choosing {
		lines[1] = "Click an army to swap with"
	}
	return append(lines, g.player.active.roster()...)
}

// panelCorner returns where on the screen the panel's top left corner is.
func (g *Game) panelCorner() image.Point {
	return image.Pt(g.levels.current.board.pixels().X, 0)
}

// drawPanel shows the phase, the active army, the selected tile, the battle stats and the buttons,
// and the queue below the map.
func (g *Game) drawPanel(screen *ebiten.Image) {
	background := color.RGBA{R: 24, G: 26, B: 38, A: 255}
	board, size := g.levels.current.board.pixels(), g.screenSize()
	vector.FillRect(screen, float32(board.X), 0, panelWidth, float32(size.Y), background, false)
	vector.FillRect(screen, 0, float32(board.Y), float32(board.X), float32(size.Y-board.Y), background, false)
	ebitenutil.DebugPrintAt(screen, g.queueLine(), 5, board.Y-1)

	if g.panel == nil {
		g.panel = ebiten.NewImage(panelWidth, panelHeight)
	}
	g.panel.Clear()
	g.drawPanelParts(g.panel)
	op := &ebiten.DrawImageOptions{}
	corner := g.panelCorner()
	op.GeoM.Translate(float64(corner.X), float64(corner.Y))
	screen.DrawImage(g.panel, op)
}

// drawPanelParts draws everything in the panel onto its own image.
func (g *Game) drawPanelParts(screen *ebiten.Image) {
	printLines(screen, phaseTop, g.phaseLines())
	const barWidth = panelWidth - 2*panelLeft
	left := float32(g.phases.ticksLeft()) / float32(phases[g.phases.current].ticks)
	vector.FillRect(screen, panelLeft, barTop, barWidth, 3, color.RGBA{R: 60, G: 64, B: 84, A: 255}, false)
	vector.FillRect(screen, panelLeft, barTop, barWidth*left, 3, startColor, false)

	printLines(screen, armyTop, g.armyLines())
	printLines(screen, tileTop, g.selectedLines())
	g.drawPanelOutlook(screen)
	if b := g.shownBattle(); b != nil {
		printLines(screen, battleTop, b.lines())
	} else {
		printLines(screen, battleTop, helpLines)
	}

	message, _ := g.nextRecruit()
	printLines(screen, recruitTop, []string{message})
	for _, b := range g.buttons {
		b.draw(screen, g)
	}
}

// shownBattle returns the battle to show the stats of, or nil. They show in the combat phase, and
// in the second main phase if the player skipped combat.
func (g *Game) shownBattle() *battle {
	if g.phases.current == PhaseSecond && g.battle != nil && g.battle.skipped {
		return g.battle
	}
	return g.liveBattle()
}

// helpLines are the controls that have no button. They show when there is no battle.
var helpLines = []string{
	"WASD         Walk",
	"Space        Attack toward the mouse",
	"Left click   Select army or tile, or",
	"             turn a start on/off",
	"Right click  Move the selected army",
	"B / Esc      Block a path / quit",
}

// printLines prints lines in the panel, one below the other.
func printLines(screen *ebiten.Image, top int, lines []string) {
	for i, line := range lines {
		ebitenutil.DebugPrintAt(screen, line, panelLeft, top+i*panelLine)
	}
}

func (b *button) draw(screen *ebiten.Image, g *Game) {
	fill := color.RGBA{R: 40, G: 43, B: 58, A: 255}
	if b.enabled(g) {
		fill = color.RGBA{R: 50, G: 100, B: 190, A: 255}
	}
	x, y := float32(b.area.Min.X), float32(b.area.Min.Y)
	width, height := float32(b.area.Dx()), float32(b.area.Dy())
	vector.FillRect(screen, x, y, width, height, fill, false)
	if b.chosen != nil && b.chosen(g) {
		vector.StrokeRect(screen, x+0.5, y+0.5, width-1, height-1, 1, startColor, false)
	}
	label := b.label
	if b.labelNow != nil {
		label = b.labelNow(g)
	}
	textX := b.area.Min.X + (b.area.Dx()-len(label)*charWidth)/2
	ebitenutil.DebugPrintAt(screen, label, textX, b.area.Min.Y-2)
}

// phaseLines tells the turn, the phase and how long it is until the next one.
func (g *Game) phaseLines() []string {
	phase := g.phases.current.String()
	if len(g.skirmishes) > 0 {
		phase += " (skirmish)"
	}
	now := fmt.Sprintf("Turn %d: %s", g.phases.number(), phase)
	tps := fmt.Sprintf("%.0f TPS", ebiten.ActualTPS())
	lines := []string{fmt.Sprintf("%-*s%s", panelChars-len(tps), now, tps)}
	if g.mode == ModeTitle {
		return append(lines, "Click/Space to start")
	}
	return append(lines, g.timeLeft())
}

// timeLeft says how long it is until the next phase, or until a paused one waits. Fights that wait for their round can make
// the combat phase longer, but they can also turn out to be off, so then "<" is before the time.
func (g *Game) timeLeft() string {
	next := g.phases.current.next()
	if g.phases.held() {
		return fmt.Sprintf("%v on Resume", next)
	}
	ticks, about := g.phases.ticksLeft(), ""
	if b := g.liveBattle(); b != nil && len(b.waiting) > 0 {
		rounds := (len(b.waiting) + maxFights - 1) / maxFights
		ticks += rounds * combatSteps * stepTicks
		about = "<"
	}
	seconds := fmt.Sprintf("in %s%.1f s", about, float64(ticks)/ebiten.DefaultTPS)
	if g.phases.paused {
		return "Pauses " + seconds
	}
	return fmt.Sprintf("%v %s", next, seconds)
}

// selectedLines tells about the selected tile and the armies of those who stand on it.
func (g *Game) selectedLines() []string {
	if g.selected == nil {
		return []string{"Left click a tile to see its army"}
	}
	p := *g.selected
	tile, _ := g.levels.current.board.Tile(p)
	title := fmt.Sprintf("Tile %d, %d: %s", p.X, p.Y, tile.Name)
	if slices.Contains(g.levels.current.Starts, p) {
		title = fmt.Sprintf("Tile %d, %d: starting position, off", p.X, p.Y)
		if g.startActive(p) {
			title = fmt.Sprintf("Tile %d, %d: starting position, active", p.X, p.Y)
		}
	}
	name := g.player.Name
	if army := g.player.attached(); army != nil {
		name += " and " + army.name()
	}
	lines := append([]string{title}, armyLines(name, g.player.ranks(), p)...)
	for _, army := range g.player.armies {
		if !army.attached() {
			lines = append(lines, armyLines(army.name(), rank(army.units), p)...)
		}
	}
	for _, army := range armiesOf(withoutLeader(g.units)) {
		lines = append(lines, armyLines("Unrecruited", army, p)...)
	}
	for _, army := range enemyArmies(g.enemies) {
		name := "Enemies"
		if e := army[0].occupant.(*Enemy); e.boss {
			name = e.Name
		}
		about := armyLines(name, army, p)
		if len(about) > 0 && len(army) > 1 && len(lines) == 1 {
			about = append(about, positionsLine(army))
		}
		lines = append(lines, about...)
	}
	if len(lines) == 1 {
		lines = append(lines, "Nobody is here")
	}
	const most = (battleTop - tileTop) / panelLine
	for len(lines) > most {
		// Leave out the details of the first armies, to have room for more of them. The attached
		// one is the first.
		i := slices.IndexFunc(lines, func(line string) bool { return strings.HasPrefix(line, "  ") })
		if i < 0 {
			return lines[:most]
		}
		lines = slices.Delete(lines, i, i+1)
	}
	return lines
}

// positionsLine lists everyone in an army with their positions and the health they have left. It is cut off
// where the panel ends.
func positionsLine(army []ranked) string {
	line := " "
	for _, m := range army {
		if m.standing() {
			line += fmt.Sprintf(" %d %s %d ", m.position, m.entity().Name, m.entity().healthLeft())
		}
	}
	line = strings.TrimRight(line, " ")
	return line[:min(len(line), panelChars)]
}

// armyLines sums up an army for a tile that someone in it stands on. It is empty if nobody does.
func armyLines(name string, army []ranked, tile image.Point) []string {
	here, all, waiting, health, fullHealth, weight := 0, 0, 0, 0, 0, 0.0
	for _, m := range army {
		if !m.standing() {
			continue
		}
		e := m.entity()
		all++
		health += e.healthLeft()
		fullHealth += e.Health
		if _, ok := m.occupant.(*Adventurer); !ok {
			// An army's weight is without its adventurer.
			weight += e.Weight
		}
		if u, ok := m.occupant.(*Unit); ok && u.waiting {
			waiting++
		}
		if m.standsOn() == tile {
			here++
		}
	}
	if here == 0 {
		return nil
	}
	count := fmt.Sprintf("%s: %d of %d here", name, here, all)
	if waiting > 0 {
		count += fmt.Sprintf(", %d new", waiting)
	}
	return []string{count, fmt.Sprintf("  HP %d/%d, weight %.2f", health, fullHealth, weight)}
}
