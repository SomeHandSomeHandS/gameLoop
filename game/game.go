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
	board   *Board
	input   *Input
	levels  *Levels
	sprites *Sprites
	player  *Player
	route   *Route
	walkers []*Walker

	mode          Mode
	gameOverCount int

	touchIDs   []ebiten.TouchID
	gamepadIDs []ebiten.GamepadID
	keys       []ebiten.Key
}

var (
	tilesImage, spriteImage *ebiten.Image
)

const (
	screenWidth  = 240
	screenHeight = 240
	boardSize    = 4

	// The adventurer starts on the path below the house.
	playerStartX = 114
	playerStartY = 120
)

const (
	tileSize        = 16
	ModeTitle  Mode = iota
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

	g.board, err = NewBoard(boardSize)
	if err != nil {
		return nil, err
	}

	g.sprites, err = InitSprites()
	if err != nil {
		return nil, err
	}

	spriteImage = g.sprites.spriteImage

	g.player = NewPlayer(playerStartX, playerStartY)
	g.startLevel()

	return g, nil
}

// startLevel puts the current level's walkers on their start points.
func (g *Game) startLevel() {
	g.route = NewRoute(g.levels.current)
	g.walkers = NewWalkers(g.levels.current.Starts)
}

// toggleBlocked blocks or opens a tile during play. Tiles the level itself makes
// solid stay that way.
func (g *Game) toggleBlocked(tile image.Point) {
	if onMap(tile) && !g.levels.current.solid(tile) {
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
	w := tilesImage.Bounds().Dx()
	tileXCount := w / tileSize

	// Draw each tile with each DrawImage call.
	// As the source images of all DrawImage calls are always same,
	// this rendering is done very efficiently.
	// For more detail, see https://pkg.go.dev/github.com/hajimehoshi/ebiten/v2#Image.DrawImage
	const xCount = screenWidth / tileSize
	// TODO wtf levels array
	for _, l := range g.levels.current.Layers {
		for i, t := range l {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(float64((i%xCount)*tileSize), float64((i/xCount)*tileSize))

			sx := (t % tileXCount) * tileSize
			sy := (t / tileXCount) * tileSize
			screen.DrawImage(tilesImage.SubImage(image.Rect(sx, sy, sx+tileSize, sy+tileSize)).(*ebiten.Image), op)
		}
	}

	g.drawBlockedTiles(screen)

	for _, w := range g.walkers {
		w.Draw(screen, g.sprites)
	}
	g.player.Draw(screen, g.sprites)

	ebitenutil.DebugPrint(screen, fmt.Sprintf("TPS: %0.2f", ebiten.ActualTPS()))
}

// drawBlockedTiles shades the tiles that were blocked during play.
func (g *Game) drawBlockedTiles(screen *ebiten.Image) {
	for i := range tilesPerLayer {
		p := tileAt(i)
		if g.route.Blocked(p) && !g.levels.current.solid(p) {
			vector.FillRect(screen, float32(p.X*tileSize), float32(p.Y*tileSize), tileSize, tileSize, color.RGBA{A: 160}, false)
		}
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}
