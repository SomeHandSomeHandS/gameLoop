package game

import (
	"fmt"
	"image"
	"image/color"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// panelWidth is how wide the panel next to the map is.
const panelWidth = 240

const (
	// charWidth is the width of a character that DebugPrint draws.
	charWidth  = 6
	panelLine  = 12
	panelLeft  = boardWidth + 5
	panelChars = (panelWidth - 10) / charWidth

	// These are the tops of the parts of the panel.
	phaseTop   = 0
	barTop     = 29
	armyTop    = 34
	tileTop    = 62
	battleTop  = 122
	recruitTop = 194
	buttonsTop = 211

	buttonHeight = 13
	buttonGap    = 2
)

// button is a part of the panel to click. Each one does the same as its key.
type button struct {
	label string
	area  image.Rectangle
	// press adds to the orders for this tick, or does something else.
	press func(g *Game, o *Orders)
	// enabled reports whether pressing it does anything now.
	enabled func(g *Game) bool
	// chosen reports whether to show it as the current choice. It can be nil.
	chosen func(g *Game) bool
}

var buttons = newButtons()

func newButtons() []button {
	inStandby := func(g *Game) bool { return g.phases.current == PhaseStandby }
	top := []button{
		{
			label:   "Shift New unit",
			press:   func(_ *Game, o *Orders) { o.newUnit = true },
			enabled: func(g *Game) bool { _, ok := g.canRecruitNew(); return ok },
		},
		{
			label:   "R Join army",
			press:   func(_ *Game, o *Orders) { o.recruit = true },
			enabled: inStandby,
		},
		{
			label:   "N Next map",
			press:   func(g *Game, _ *Orders) { g.nextLevel() },
			enabled: func(g *Game) bool { return len(g.levels.next) > 0 },
		},
	}
	command := func(label string, c Command) button {
		return button{
			label:   label,
			press:   func(_ *Game, o *Orders) { o.command, o.commanding = c, true },
			enabled: inStandby,
			chosen:  func(g *Game) bool { return g.player.army.command == c },
		}
	}
	bottom := []button{
		command("1 Behind", CommandFollowBehind),
		command("2 Front", CommandFollowInFront),
		command("3 Stop", CommandStop),
		command("4 March", CommandMarch),
	}
	return append(buttonRow(buttonsTop, top), buttonRow(buttonsTop+buttonHeight+buttonGap, bottom)...)
}

// buttonRow places buttons next to each other, as wide as the panel together. The space that
// their labels leave is shared evenly.
func buttonRow(top int, row []button) []button {
	free := panelWidth - 2*(panelLeft-boardWidth) - (len(row)-1)*buttonGap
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
// selects the tile, and turns a starting position on or off.
func (g *Game) click(p image.Point, o *Orders) {
	for _, b := range buttons {
		if p.In(b.area) && b.enabled(g) {
			b.press(g, o)
		}
	}
	if !p.In(image.Rect(0, 0, boardWidth, boardHeight)) {
		return
	}
	tile := p.Div(tileSize)
	g.selected = &tile
	g.toggleStart(tile)
}

// drawPanel shows the phase, the army, the selected tile, the battle stats and the buttons.
func (g *Game) drawPanel(screen *ebiten.Image) {
	vector.FillRect(screen, boardWidth, 0, panelWidth, screenHeight, color.RGBA{R: 24, G: 26, B: 38, A: 255}, false)

	printLines(screen, phaseTop, g.phaseLines())
	const barWidth = panelWidth - 2*(panelLeft-boardWidth)
	left := float32(g.phases.ticksLeft()) / float32(phases[g.phases.current].ticks)
	vector.FillRect(screen, panelLeft, barTop, barWidth, 3, color.RGBA{R: 60, G: 64, B: 84, A: 255}, false)
	vector.FillRect(screen, panelLeft, barTop, barWidth*left, 3, startColor, false)

	printLines(screen, armyTop, g.player.army.lines())
	printLines(screen, tileTop, g.selectedLines())
	if b := g.liveBattle(); b != nil {
		printLines(screen, battleTop, b.lines())
	} else {
		printLines(screen, battleTop, helpLines)
	}

	message, _ := g.canRecruitNew()
	printLines(screen, recruitTop, []string{message})
	for _, b := range buttons {
		b.draw(screen, g)
	}
}

// helpLines are the controls that have no button. They show when there is no battle.
var helpLines = []string{
	"WASD         Walk",
	"Space        Attack toward the mouse",
	"Left click   Show tile, or switch a",
	"             starting position on/off",
	"Right click  Block or open a path",
	"Esc          Quit",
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
	textX := b.area.Min.X + (b.area.Dx()-len(b.label)*charWidth)/2
	ebitenutil.DebugPrintAt(screen, b.label, textX, b.area.Min.Y-2)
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
		return append(lines, "Click or press Space to start")
	}
	return append(lines, g.timeLeft())
}

// timeLeft says how long it is until the next phase. Fights that wait for their round can make
// the combat phase longer, but they can also turn out to be off.
func (g *Game) timeLeft() string {
	ticks, about := g.phases.ticksLeft(), ""
	if b := g.liveBattle(); b != nil && len(b.waiting) > 0 {
		rounds := (len(b.waiting) + maxFights - 1) / maxFights
		ticks += rounds * combatSteps * stepTicks
		about = "up to "
	}
	return fmt.Sprintf("Next: %v in %s%.1f s", g.phases.current.next(), about, float64(ticks)/ebiten.DefaultTPS)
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
	lines := append([]string{title}, armyLines(g.player.Name+"'s army", g.player.ranks(), p)...)
	for _, army := range armiesOf(withoutLeader(g.units)) {
		lines = append(lines, armyLines("Unrecruited", army, p)...)
	}
	for _, army := range enemyArmies(g.enemies) {
		name := "Enemies"
		if e := army[0].occupant.(*Enemy); e.boss {
			name = e.Name
		}
		lines = append(lines, armyLines(name, army, p)...)
	}
	if len(lines) == 1 {
		lines = append(lines, "Nobody is here")
	}
	return lines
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
		if slices.Contains(standingTiles(m), tile) {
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
