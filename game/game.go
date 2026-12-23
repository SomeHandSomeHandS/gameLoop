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
	input   *Input
	levels  *Levels
	player  *Player
	route   *Route
	walkers []*Walker

	adventurers map[string]Adventurer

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

	g.adventurers, err = loadAdventurers(adventurersFile)
	if err != nil {
		return nil, err
	}

	g.player = NewPlayer(g.adventurers[playerAdventurer], playerStartX, playerStartY)
	g.startLevel()

	return g, nil
}

// startLevel puts the current level's walkers on their start points.
func (g *Game) startLevel() {
	g.route = NewRoute(g.levels.current)
	g.walkers = NewWalkers(g.adventurers[walkerAdventurer], g.levels.current.Starts)
}

// toggleBlocked blocks or opens a sprite path tile during play. Other tiles
// stay blocked.
func (g *Game) toggleBlocked(tile image.Point) {
	if g.levels.current.board.SpritePath(tile) {
		g.route.SetBlocked(tile, !g.route.Blocked(tile))
	}
}

func (g *Game) Update() error {
	g.player.Update()
	for _, w := range g.walkers {
		w.Animate()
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
		for _, w := range g.walkers {
			w.Update(g.route)
		}

	case ModeGameOver:
		return ebiten.Termination
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.levels.current.board.Draw(screen)
	g.drawBlockedTiles(screen)

	for _, w := range g.walkers {
		w.Draw(screen)
	}
	g.player.Draw(screen)

	ebitenutil.DebugPrint(screen, fmt.Sprintf("TPS: %0.2f", ebiten.ActualTPS()))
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
