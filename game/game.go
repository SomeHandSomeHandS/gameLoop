package game

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"log"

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

	// crowd is the player and the units together.
	crowd *Crowd

	entities *Entities

	// phases runs only while playing, and carries on across map changes.
	phases PhaseLoop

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

// startLevel puts new units on the current level's start points. The adventurer
// leaves its army behind on the last level.
func (g *Game) startLevel() {
	g.route = NewRoute(g.levels.current)
	g.ground = NewGround(g.levels.current)
	g.units = NewUnits(g.entities.units[startUnit], g.levels.current.Starts)
	g.player.army = Army{}
	g.crowd = NewCrowd(g.levels.current.board, g.player, g.units)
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
		// update game state
		g.player.Walk(g.input.Dir())
		if shouldRecruit(inpututil.IsKeyJustPressed) {
			g.player.Recruit(g.units)
		}
		if c, ok := pressedCommand(inpututil.IsKeyJustPressed); ok {
			g.player.Command(c)
		}
		g.player.LeadArmy(g.route, g.ground)
		for _, u := range g.units {
			if u.leader == nil {
				u.Update(g.route)
			}
		}
		g.crowd.arrange()
		g.phases.Update()

	case ModeGameOver:
		return ebiten.Termination
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.levels.current.board.Draw(screen)
	g.drawBlockedTiles(screen)

	for _, m := range g.crowd.drawOrder() {
		if u, ok := m.(*Unit); ok && u.leader != nil {
			drawArmyMark(screen, u)
		}
		m.entity().Draw(screen)
	}

	ebitenutil.DebugPrint(screen, fmt.Sprintf("TPS: %0.2f\nPhase: %v\n%v", ebiten.ActualTPS(), g.phases.current, &g.player.army))
}

// drawArmyMark underlines a unit that has been recruited.
func drawArmyMark(screen *ebiten.Image, u *Unit) {
	const width, height = 14, 3
	x, y := u.drawnFeet()
	vector.FillRect(screen, float32(x)-width/2, float32(y)-1, width, height, color.RGBA{R: 40, G: 90, B: 220, A: 255}, false)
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
