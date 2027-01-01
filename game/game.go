package game

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"log"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/examples/resources/images"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Mode int

// Game represents the game state and logic.
type Game struct {
	input  *Input
	levels *Levels
	player *Adventurer
	route  *Route
	// units are all the army units on the map, recruited or not.
	units []*Unit

	// enemies are all the enemies left on the map, with the bosses.
	enemies []*Enemy
	// boss is the one at the level's Boss tile, which the waves depend on. It is nil on a map
	// without one.
	boss *Enemy

	// crowd is the player, the units and the enemies together.
	crowd *Crowd

	entities *Entities

	// phases runs only while playing, and starts over on every map.
	phases PhaseLoop
	// skipping is whether the rest of the phase is being played at once.
	skipping bool
	// battle is set up at the end of the main phase and fought in the combat phase. It
	// is nil if there was no enemy.
	battle *battle
	// skirmishes are the adventurer's fights outside the battle.
	skirmishes []skirmish
	// ordered is the enemy that the player wants to attack, until the adventurer attacks it.
	ordered *ranked
	// roll decides which attacks hit.
	roll roller

	// outlook is who is about to march and to battle, as of outlookAge ticks ago.
	outlook    outlook
	outlookAge int

	// selected is the tile that the panel tells about, or nil.
	selected *image.Point
	// start is the active starting position, where new units come in, or nil.
	start *image.Point

	// queue has the units to recruit, the first one next.
	queue []queued
	// newCommand is what units that are queued from now on do once they have come in.
	newCommand Command
	// choosing is whether the next click on the map picks an army to swap with.
	choosing bool
	// pick is the unit that was last queued, which Shift queues again.
	pick string
	// buttons are all the buttons in the panel.
	buttons []button
	// panel is the image that the panel is drawn on.
	panel *ebiten.Image

	mode          Mode
	gameOverCount int

	// glowTick counts the ticks for the glow around occupied tiles.
	glowTick int

	keys []ebiten.Key
}

var tilesImage *ebiten.Image

const (
	// The adventurer starts here, in the middle of a path tile below the house, unless the map has
	// another place for it.
	playerStartX = 7*tileSize + unitOffsetX
	playerStartY = 9*tileSize + unitOffsetY
)

const (
	tileSize       = 16
	ModeTitle Mode = iota
	ModeGame
	ModeGameOver
	// ModeDefeat is after the adventurer has fallen, until the player tries again.
	ModeDefeat
)

func init() {
	// Decode an image from the image file's byte slice.
	img, _, err := image.Decode(bytes.NewReader(images.Tiles_png))
	if err != nil {
		log.Fatal(err)
	}
	tilesImage = ebiten.NewImageFromImage(img)

}

// NewGame generates a new Game object.
func NewGame() (*Game, error) {

	var err error

	g := &Game{
		mode: ModeTitle,
		roll: randomRoll,
	}

	g.input, err = NewInput()
	if err != nil {
		return nil, err
	}

	g.levels, err = InitLevels(levelsDir)
	if err != nil {
		return nil, err
	}

	g.entities, err = loadEntities(entitiesFile)
	if err != nil {
		return nil, err
	}

	for _, level := range append([]*Level{g.levels.current}, g.levels.next...) {
		if err := level.checkRoom(g.entities.enemies[levelEnemy], g.entities.enemies[levelBoss]); err != nil {
			return nil, fmt.Errorf("invalid level %q: %w", level.Name, err)
		}
	}

	g.pick = g.entities.recruits[0]
	g.buttons = newButtons(g.entities.recruits)

	g.player = NewAdventurer(g.entities.adventurers[playerAdventurer], playerStartX, playerStartY)
	g.startLevel()

	return g, nil
}

// nextLevel goes to the next map, if there is one and the adventurer hasn't just fallen.
func (g *Game) nextLevel() {
	if g.player.healthLeft() <= 0 {
		return
	}
	previous := g.levels.current
	g.levels.setLevel()
	if g.levels.current != previous {
		g.startLevel()
	}
}

// placePlayer puts the adventurer on the current level's place for it. Without one it stays where
// it is, unless that is off this map.
func (g *Game) placePlayer() {
	level := g.levels.current
	if level.Hero != nil {
		g.player.x, g.player.y = unitPosition(*level.Hero)
	} else if !level.board.contains(g.player.tile()) {
		g.player.x, g.player.y = playerStartX, playerStartY
	}
}

// startLevel puts new units and enemies on the current level and starts over
// from the start phase. The adventurer leaves its armies behind on the last level.
func (g *Game) startLevel() {
	g.route = NewRoute(g.levels.current)
	g.placePlayer()
	g.player.leaveArmies()
	g.player.scene = scene{}
	g.phases = PhaseLoop{}
	g.battle = nil
	g.skirmishes, g.ordered = nil, nil
	g.selected, g.start = nil, nil
	g.queue, g.newCommand = nil, CommandMarch
	g.choosing = false
	g.player.recovery = 0
	g.crowd = NewCrowd(g.levels.current.board, g.player, nil)
	g.units = nil
	for _, u := range NewUnits(g.entities.units[startUnit], g.levels.current.Starts) {
		if g.crowd.canAdd(u.Size) {
			g.addUnit(u)
		}
	}
	g.enemies = NewEnemies(g.entities.enemies[levelEnemy], g.levels.current.Enemies)
	g.boss = nil
	if tile := g.levels.current.Boss; tile != nil {
		g.boss = NewBoss(g.entities.enemies[levelBoss], *tile)
		g.enemies = append(g.enemies, g.boss)
	}
	for _, tile := range g.levels.current.MoreBosses {
		g.enemies = append(g.enemies, NewBoss(g.entities.enemies[levelBoss], tile))
	}
	g.crowd.addEnemies(g.enemies)
	g.crowd.settle()
	g.aimRoute()
	g.outlook, g.outlookAge = g.lookAhead(), 0
}

// aimRoute sends units to the level's end points. Where an enemy holds one, they
// head for the sprite path tiles next to that enemy instead, to fight it.
func (g *Game) aimRoute() {
	var ends []image.Point
	for _, end := range g.levels.current.Ends {
		ends = append(ends, g.openTilesAt(end)...)
	}
	g.route.SetEnds(ends)
}

// openTilesAt returns p if no enemy holds it, or else the sprite path tiles next to that
// enemy. If other enemies hold all of those, it returns the ones next to them, and so on.
func (g *Game) openTilesAt(p image.Point) []image.Point {
	checked := map[image.Point]bool{p: true}
	for held := []image.Point{p}; len(held) > 0; {
		var open, next []image.Point
		for _, q := range held {
			i := slices.IndexFunc(g.enemies, func(e *Enemy) bool { return e.holds(q) })
			if i < 0 {
				open = append(open, q)
				continue
			}
			for j := range tilesPerLayer {
				if r := tileAt(j); !checked[r] && g.enemies[i].touches(r) && g.levels.current.board.SpritePath(r) {
					checked[r] = true
					next = append(next, r)
				}
			}
		}
		if len(open) > 0 {
			return open
		}
		held = next
	}
	return nil
}

// addUnit puts one more unit on the map.
func (g *Game) addUnit(u *Unit) {
	g.crowd.addUnit(u)
	g.units = append(g.units, u)
}

// sendWave puts a new unit on every start point that has room for it, as long as
// friendlyCap allows.
func (g *Game) sendWave() {
	for _, u := range NewUnits(g.entities.units[startUnit], g.levels.current.Starts) {
		u.crowd = g.crowd
		if g.crowd.canAdd(u.Size) && u.fits(u.to) {
			g.addUnit(u)
		}
	}
}

// waveDue reports whether this is the tick to send a new wave. The first units are
// on the map from the beginning, and once the boss is defeated no more come.
func (g *Game) waveDue() bool {
	turns := g.levels.current.WaveTurns
	return turns > 0 && g.boss.healthLeft() > 0 &&
		g.phases.current == PhaseStart && g.phases.starting() &&
		g.phases.turn > 0 && g.phases.turn%turns == 0
}

// toggleBlocked blocks or opens a sprite path tile during play. Other tiles
// stay blocked.
func (g *Game) toggleBlocked(tile image.Point) {
	if g.levels.current.board.SpritePath(tile) {
		g.route.SetBlocked(tile, !g.route.Blocked(tile))
	}
}

// animate advances everyone's animation by one tick.
func (g *Game) animate() {
	g.glowTick++
	g.player.Animate()
	for _, u := range g.units {
		u.Animate()
	}
	for _, e := range g.enemies {
		e.Animate()
	}
}

func (g *Game) Update() error {
	g.animate()

	switch g.mode {
	case ModeTitle:
		if _, click := leftClick(); click || attackPressed() {
			g.mode = ModeGame
		}

	case ModeGame:
		if shouldEndGame(inpututil.IsKeyJustPressed) {
			g.mode = ModeGameOver
			return nil
		}

		size := g.screenSize()
		orders := g.input.Orders()
		// A smaller map has the panel where a larger one has tiles.
		orders.moving = orders.moving && g.levels.current.board.contains(orders.goal)
		if shouldChangeLevel(inpututil.IsKeyJustPressed) {
			g.nextLevel()
		}
		if p, ok := leftClick(); ok {
			g.click(p, &orders)
		}
		if shouldToggleBlocked(inpututil.IsKeyJustPressed) {
			g.toggleBlocked(image.Pt(ebiten.CursorPosition()).Div(tileSize))
		}
		g.playTick(orders)
		if g.screenSize() != size {
			g.FitWindow()
		}

	case ModeDefeat:
		if shouldEndGame(inpututil.IsKeyJustPressed) {
			g.mode = ModeGameOver
		} else if shouldRetry(inpututil.IsKeyJustPressed) {
			g.retry()
		}

	case ModeGameOver:
		return ebiten.Termination
	}
	return nil
}

// playTick plays one tick of the current phase, or all that is left of it if the player skips it.
func (g *Game) playTick(o Orders) {
	if o.togglePause {
		g.togglePause()
	}
	if o.skip {
		g.skipPhase(o)
	} else {
		g.playPhaseTick(o)
	}
	g.updateOutlook()
}

// playPhaseTick plays one tick of the current phase. Orders that the phase doesn't
// allow are ignored.
func (g *Game) playPhaseTick(o Orders) {
	if g.waveDue() {
		g.sendWave()
	}
	// The adventurer can walk and attack in every phase, and everyone else only in theirs.
	g.player.Walk(o.dir, o.walking)
	// Armies take these orders at any time, but carry them out only in the main phase.
	if o.commanding {
		g.player.Command(o.command)
	}
	if o.toggleAttached {
		g.player.ToggleAttached()
	}
	if o.moving {
		g.player.Move(o.goal)
	}
	if o.reinforce {
		g.player.Reinforce()
	}
	if o.swap {
		g.pressSwap()
	}
	g.player.Rotate(o.rotate)
	if g.phases.current != PhaseCombat {
		g.player.rotateArmies()
	}
	if g.phases.current == PhaseSecond {
		g.player.swapFronts()
	}
	if g.phases.current == PhaseMain {
		g.move()
	} else {
		for _, u := range g.units {
			u.Halt()
		}
	}
	if o.newUnit {
		g.queueUnit(g.pick)
	}
	if g.phases.current.recruits() {
		g.recruitQueued()
	}
	if g.phases.current == PhaseMain && g.phases.ending() {
		g.battle = nil
		if enemies := standing(g.enemies); len(enemies) > 0 {
			g.battle = newBattle(g.phases.number(), g.roll, g.player, g.units, enemies)
		}
	}
	if g.phases.current == PhaseStandby {
		if o.recruit {
			g.player.Recruit(g.units)
		}
		if g.phases.ending() {
			for _, u := range g.units {
				u.waiting = false
			}
		}
	}
	g.fight(o)
	g.removeFallen()
	g.crowd.arrange()
	g.phases.Update()
}

// fight plays one tick of all the fights: the battle in the combat phase, and the
// adventurer's skirmishes at any time. All attacks in one tick land together.
func (g *Game) fight(o Orders) {
	for _, m := range g.crowd.members {
		e := m.entity()
		e.recovery = max(0, e.recovery-1)
	}
	b := g.liveBattle()
	// Each round of fights gets all the steps.
	if b != nil && (g.phases.starting() || g.phases.tick == combatSteps*stepTicks) && b.startRound() {
		g.phases.restart()
	}
	if b != nil && g.phases.starting() && b.rounds <= 1 {
		// Whoever is in a skirmish is in the battle now.
		g.skirmishes = nil
	}

	if o.attacking {
		g.order(o.target)
	}
	strikes := g.playerStrike()
	if !g.skipping {
		// A skirmish isn't part of the phase, and the player can't defend while skipping.
		strikes = append(strikes, g.fightBack()...)
	}
	if step, ok := g.phases.step(); ok && b != nil {
		strikes = append(strikes, b.play(step)...)
	}
	land(strikes)
}

// liveBattle returns the battle in the combat phase, and nil in the others.
func (g *Game) liveBattle() *battle {
	if g.phases.current != PhaseCombat {
		return nil
	}
	return g.battle
}

// removeFallen takes everyone who has finished falling off the map. In the combat phase they
// stay until its last tick. The adventurer's fall ends the level.
func (g *Game) removeFallen() {
	fallen := func(m occupant) bool { return m.entity().down >= attackTicks+fallAnimation.ticks() }
	for _, m := range g.crowd.members {
		if e := m.entity(); e.healthLeft() <= 0 {
			e.down++
		}
	}
	if g.phases.current == PhaseCombat && g.phases.ticksLeft() > 1 || !slices.ContainsFunc(g.crowd.members, fallen) {
		return
	}

	fallenUnit := func(u *Unit) bool { return fallen(u) }
	g.units = slices.DeleteFunc(g.units, fallenUnit)
	g.player.removeUnits(fallenUnit)
	g.crowd.members = slices.DeleteFunc(g.crowd.members, func(m occupant) bool {
		return fallen(m) && m != occupant(g.player)
	})
	// The battle still has the old list, for its stats.
	g.enemies = slices.DeleteFunc(slices.Clone(g.enemies), func(e *Enemy) bool { return fallen(e) })
	g.aimRoute()
	if fallen(g.player) {
		g.mode = ModeDefeat
	}
}

// retry starts the level over with a healthy adventurer at its starting place.
func (g *Game) retry() {
	g.player = NewAdventurer(g.entities.adventurers[playerAdventurer], playerStartX, playerStartY)
	g.startLevel()
	g.mode = ModeGame
}

// move plays one tick of the main phase, in which all units can move as many tiles as their
// speed allows.
func (g *Game) move() {
	if g.phases.starting() {
		for _, u := range g.units {
			speed := u.Speed
			if u.army != nil {
				speed = u.army.speed()
			}
			u.tilesLeft = tilesPerTurn(speed)
			if u.waiting {
				u.tilesLeft = 0
			}
			u.resting = false
		}
		// Whoever was in the way may go on now.
		for _, army := range g.player.armies {
			army.settled, army.behind = false, nil
		}
	}
	if !g.phases.paused {
		for _, u := range g.units {
			// It can't start on more tiles than there is time for.
			inTime := math.Floor(float64(g.phases.ticksLeft()) * u.pace() / tileSize)
			u.tilesLeft = min(u.tilesLeft, inTime)
		}
	}

	g.player.reinforceArmies(func(speed float64) bool {
		return g.phases.paused || float64(g.phases.ticksLeft())*speed >= tileSize
	})
	g.player.LeadArmies(g.route)
	for _, u := range g.units {
		if u.army == nil {
			u.Update(g.route)
		}
	}
	if g.phases.ending() {
		g.player.finishReinforcing()
	}
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.levels.current.board.Draw(screen)
	// Behind everything else on the map.
	g.drawOccupied(screen)
	g.drawBlockedTiles(screen)
	g.drawStarts(screen)
	g.drawSelected(screen)
	g.drawGoal(screen)

	for _, m := range g.crowd.drawOrder() {
		if u, ok := m.(*Unit); ok && u.army != nil {
			c := armyColor
			if u.waiting {
				c = waitingColor
			}
			if u.army == g.player.active {
				drawActiveMark(screen, &u.Entity)
			}
			drawMark(screen, &u.Entity, c)
		}
		if e, ok := m.(*Enemy); ok {
			drawMark(screen, &e.Entity, enemyColor)
		}
		m.entity().Draw(screen)
	}
	for _, m := range g.crowd.members {
		e := m.entity()
		if _, ok := m.(*Enemy); ok {
			drawHealthBar(screen, e, enemyColor)
		} else if e.shownHealth() < e.Health {
			drawHealthBar(screen, e, armyColor)
		}
	}

	for _, army := range g.player.armies {
		drawPositions(screen, rank(army.units))
	}
	for _, army := range enemyArmies(g.enemies) {
		drawPositions(screen, army)
	}

	g.drawOutlook(screen)
	g.drawPursuit(screen)
	drawHitWords(screen, g.crowd.members, g.levels.current.board.pixels().X)
	g.drawPanel(screen)
	if g.mode == ModeDefeat {
		middle := g.levels.current.board.pixels().Div(2)
		ebitenutil.DebugPrintAt(screen, g.player.Name+" has fallen.\nPress Enter to try again.", middle.X-75, middle.Y-20)
	}
}

var (
	armyColor  = color.RGBA{R: 40, G: 90, B: 220, A: 255}
	enemyColor = color.RGBA{R: 220, G: 40, B: 40, A: 255}
	// waitingColor is for new units that can't move yet.
	waitingColor = color.RGBA{R: 190, G: 200, B: 220, A: 255}
)

const healthBarHeight = 3

// healthBarTop returns the top of the place for the entity's health bar, over its head.
func (e *Entity) healthBarTop() float64 {
	// plume is how far a helmet's plume can stick out above the body.
	const plume = 3
	_, y := e.drawnFeet()
	return y - (bodyUp+plume)*e.scale() - healthBarHeight - 1
}

// drawHealthBar shows over an entity's head how much of its health is left, if any.
func drawHealthBar(screen *ebiten.Image, e *Entity, c color.Color) {
	if e.shownHealth() <= 0 {
		return
	}
	const height = healthBarHeight
	width := float32(min(16*e.scale(), tileSize))
	x, _ := e.drawnFeet()
	left, top := float32(x)-width/2, float32(e.healthBarTop())
	full := width * float32(e.shownHealth()) / float32(e.Health)
	vector.FillRect(screen, left, top, width, height, color.RGBA{A: 255}, false)
	vector.FillRect(screen, left, top, full, height, c, false)
}

// drawPositions shows everyone's position in an army of more than one next to them. It is on the
// outside of their formation, and higher up for those at the top of it, so that nobody covers another's.
func drawPositions(screen *ebiten.Image, army []ranked) {
	if len(army) < 2 {
		return
	}
	for _, r := range army {
		x, y := r.entity().drawnFeet()
		left, top := int(x)+4, int(y)-12
		if r.entity().shift.x < 0 {
			left = int(x) - 4 - charWidth
		}
		if r.entity().shift.y < 0 {
			top -= 9
		}
		ebitenutil.DebugPrintAt(screen, fmt.Sprint(r.position), left, top)
	}
}

// markWidth is how wide the line under an entity is, which is never wider than its tile.
func (e *Entity) markWidth() float32 {
	return float32(min(14*e.scale(), tileSize))
}

// drawMark underlines an entity, to show whose side it is on.
func drawMark(screen *ebiten.Image, e *Entity, c color.Color) {
	const height = 3
	width := e.markWidth()
	x, y := e.drawnFeet()
	vector.FillRect(screen, float32(x)-width/2, float32(y)-1, width, height, c, false)
}

// drawActiveMark puts a line around the mark of a unit in the active army.
func drawActiveMark(screen *ebiten.Image, e *Entity) {
	width := e.markWidth() + 2
	x, y := e.drawnFeet()
	vector.FillRect(screen, float32(x)-width/2, float32(y)-2, width, 5, activeColor, false)
}

// drawGoal outlines the tile that the active army was sent to.
func (g *Game) drawGoal(screen *ebiten.Image) {
	if army := g.player.active; army != nil && army.command == CommandMove {
		outlineTile(screen, army.goal, 3, activeColor)
	}
}

// drawBlockedTiles shades the tiles that were blocked during play.
func (g *Game) drawBlockedTiles(screen *ebiten.Image) {
	for i := range tilesPerLayer {
		p := tileAt(i)
		if g.route.Blocked(p) && g.levels.current.board.SpritePath(p) {
			vector.FillRect(screen, float32(p.X*tileSize), float32(p.Y*tileSize), tileSize, tileSize, color.RGBA{A: 160}, false)
		}
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	size := g.screenSize()
	return size.X, size.Y
}
