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
	// ground is where units can follow the player, including off the sprite path.
	ground *Route
	// units are all the army units on the map, recruited or not.
	units []*Unit

	// enemies are all the enemies left on the map, with the boss.
	enemies []*Enemy
	// boss is nil on a map without one.
	boss *Enemy

	// crowd is the player, the units and the enemies together.
	crowd *Crowd

	entities *Entities

	// phases runs only while playing, and starts over on every map.
	phases PhaseLoop
	// battle is set up at the end of the main phase and fought in the combat phase. It
	// is nil if there was no enemy.
	battle *battle

	// overtime is how many ticks the main phase has gone on for the army to catch up, and
	// stillTicks is for how many of the latest ones nobody in it moved.
	overtime, stillTicks int

	mode          Mode
	gameOverCount int

	touchIDs   []ebiten.TouchID
	gamepadIDs []ebiten.GamepadID
	keys       []ebiten.Key
}

var tilesImage *ebiten.Image

const (
	screenWidth  = 240
	screenHeight = 240

	// The adventurer starts on the path below the house.
	playerStartX = 114
	playerStartY = 120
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

	g.player = NewAdventurer(g.entities.adventurers[playerAdventurer], playerStartX, playerStartY)
	g.startLevel()

	return g, nil
}

// startLevel puts new units and enemies on the current level and starts over
// from the start phase. The adventurer leaves its army behind on the last level.
func (g *Game) startLevel() {
	g.route = NewRoute(g.levels.current)
	g.ground = NewGround(g.levels.current)
	g.player.army = Army{}
	g.phases = PhaseLoop{}
	g.battle = nil
	g.overtime, g.stillTicks = 0, 0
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
	g.crowd.addEnemies(g.enemies)
	g.aimRoute()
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
		blocked := !g.route.Blocked(tile)
		g.route.SetBlocked(tile, blocked)
		g.ground.SetBlocked(tile, blocked)
	}
}

func (g *Game) Update() error {
	g.player.Animate()
	for _, u := range g.units {
		u.Animate()
	}
	for _, e := range g.enemies {
		e.Animate()
	}

	switch g.mode {
	case ModeTitle:
		if g.isKeyJustPressed() {
			g.mode = ModeGame
		}

	case ModeGame:
		if shouldEndGame(inpututil.IsKeyJustPressed) {
			g.mode = ModeGameOver
			return nil
		}

		if g.isKeyJustPressed() {
			// update game state and layers
			previous := g.levels.current
			g.levels.setLevel()
			if g.levels.current != previous {
				g.startLevel()
			}
		}
		if tile, ok := blockedTileClick(); ok {
			g.toggleBlocked(tile)
		}
		g.playTick(g.input.Orders())

	case ModeDefeat:
		if shouldEndGame(inpututil.IsKeyJustPressed) {
			g.mode = ModeGameOver
		} else if g.isKeyJustPressed() {
			g.retry()
		}

	case ModeGameOver:
		return ebiten.Termination
	}
	return nil
}

// playTick plays one tick of the current phase. Orders that the phase doesn't
// allow are ignored.
func (g *Game) playTick(o Orders) {
	if g.waveDue() {
		g.sendWave()
	}
	if g.phases.current == PhaseMain {
		g.move(o)
		if g.phases.ticksLeft() == 1 {
			if g.catchingUp() {
				g.crowd.arrange()
				return
			}
			g.overtime, g.stillTicks = 0, 0
			g.battle = nil
			if len(g.enemies) > 0 {
				g.battle = newBattle(g.phases.number(), g.player, g.units, g.enemies)
			}
		}
	} else {
		g.player.Walk(0, false)
		for _, u := range g.units {
			u.Halt()
		}
	}
	if g.phases.current == PhaseStandby {
		if o.recruit {
			g.player.Recruit(g.units)
		}
		if o.commanding {
			g.player.Command(o.command)
		}
	}
	// All the fights are over in the first tick, however long the phase is.
	if g.phases.current == PhaseCombat && g.phases.starting() && g.battle != nil {
		g.battle.run()
		g.removeDefeated()
	}
	g.crowd.arrange()
	g.phases.Update()
}

// removeDefeated takes everyone without health off the map. The adventurer's fall ends
// the level.
func (g *Game) removeDefeated() {
	fallen := func(u *Unit) bool { return u.healthLeft() <= 0 }
	g.units = slices.DeleteFunc(g.units, fallen)
	g.player.army.units = slices.DeleteFunc(g.player.army.units, fallen)
	g.crowd.removeDefeated()
	if left := standing(g.enemies); len(left) < len(g.enemies) {
		g.enemies = left
		g.aimRoute()
	}
	if g.player.healthLeft() <= 0 {
		g.mode = ModeDefeat
	}
}

// retry starts the level over with a healthy adventurer at its starting place.
func (g *Game) retry() {
	g.player = NewAdventurer(g.entities.adventurers[playerAdventurer], playerStartX, playerStartY)
	g.startLevel()
	g.mode = ModeGame
}

// maxOvertime is the most ticks that the main phase waits for the army. Crossing the
// whole map takes less.
const maxOvertime = 300

// catchingUp reports whether the main phase has to wait for units that follow the
// adventurer. They are done once none of them has moved for two ticks, as the first
// one to stop can still make room for another.
func (g *Game) catchingUp() bool {
	if !g.player.army.following() {
		return false
	}
	g.overtime++
	if slices.ContainsFunc(g.player.army.units, func(u *Unit) bool { return u.moving }) {
		g.stillTicks = 0
	} else {
		g.stillTicks++
	}
	return g.stillTicks < 2
}

// move plays one tick of the main phase, in which everyone can move as many
// tiles as their speed allows. Units that follow the adventurer can go on until they
// have caught up.
func (g *Game) move(o Orders) {
	if g.phases.starting() {
		g.player.tilesLeft = tilesPerTurn(g.player.Speed)
		for _, u := range g.units {
			speed := u.Speed
			if u.leader != nil {
				speed = u.leader.army.speed()
			}
			u.tilesLeft = tilesPerTurn(speed)
		}
	}
	for _, u := range g.units {
		if u.leader != nil && u.leader.army.following() {
			u.tilesLeft = math.Inf(1)
			if g.overtime > maxOvertime {
				u.tilesLeft = 0
			}
			continue
		}
		if float64(g.phases.ticksLeft())*u.pace() < tileSize {
			// It wouldn't reach another tile before the phase ends.
			u.tilesLeft = 0
		}
	}

	// The adventurer's own time is up when the phase only waits for the army.
	g.player.Walk(o.dir, o.walking && g.overtime == 0)
	g.player.LeadArmy(g.route, g.ground)
	for _, u := range g.units {
		if u.leader == nil {
			u.Update(g.route)
		}
	}
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.levels.current.board.Draw(screen)
	g.drawBlockedTiles(screen)

	for _, m := range g.crowd.drawOrder() {
		if u, ok := m.(*Unit); ok && u.leader != nil {
			drawMark(screen, &u.Entity, armyColor)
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
		} else if e.hurt > 0 {
			drawHealthBar(screen, e, armyColor)
		}
	}

	drawPositions(screen, g.player.ranks())
	for _, army := range enemyArmies(g.enemies) {
		drawPositions(screen, army)
	}

	ebitenutil.DebugPrint(screen, fmt.Sprintf("TPS: %0.2f\nTurn: %d\nPhase: %v\n%v", ebiten.ActualTPS(), g.phases.number(), g.phases.current, &g.player.army))
	// On the first tick the fights haven't happened yet.
	if g.phases.current == PhaseCombat && !g.phases.starting() && g.battle != nil {
		g.battle.draw(screen)
	}
	if g.mode == ModeDefeat {
		ebitenutil.DebugPrintAt(screen, g.player.Name+" has fallen.\nPress Space to try again.", 45, 100)
	}
}

var (
	armyColor  = color.RGBA{R: 40, G: 90, B: 220, A: 255}
	enemyColor = color.RGBA{R: 220, G: 40, B: 40, A: 255}
)

// drawHealthBar shows over an entity's head how much of its health is left.
func drawHealthBar(screen *ebiten.Image, e *Entity, c color.Color) {
	// plume is how far a helmet's plume can stick out above the body.
	const height, plume = 3, 3
	width := float32(16 * e.Size.scale())
	x, y := e.drawnFeet()
	left, top := float32(x)-width/2, float32(y-(bodyUp+plume)*e.Size.scale())-height-1
	full := width * float32(e.healthLeft()) / float32(e.Health)
	vector.FillRect(screen, left, top, width, height, color.RGBA{A: 255}, false)
	vector.FillRect(screen, left, top, full, height, c, false)
}

// drawPositions shows everyone's position in an army of more than one, next to their
// feet.
func drawPositions(screen *ebiten.Image, army []ranked) {
	if len(army) < 2 {
		return
	}
	for _, r := range army {
		x, y := r.entity().drawnFeet()
		ebitenutil.DebugPrintAt(screen, fmt.Sprint(r.position), int(x)+4, int(y)-12)
	}
}

// drawMark underlines an entity, to show whose side it is on.
func drawMark(screen *ebiten.Image, e *Entity, c color.Color) {
	const height = 3
	width := float32(14 * e.Size.scale())
	x, y := e.drawnFeet()
	vector.FillRect(screen, float32(x)-width/2, float32(y)-1, width, height, c, false)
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
	return screenWidth, screenHeight
}
