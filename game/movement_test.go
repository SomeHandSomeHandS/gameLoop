package game

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestHeldDir(t *testing.T) {
	tests := []struct {
		name string
		held map[ebiten.Key]int
		dir  Dir
		ok   bool
	}{
		{"none", nil, 0, false},
		{"other key", map[ebiten.Key]int{ebiten.KeySpace: 5}, 0, false},
		{"up", map[ebiten.Key]int{ebiten.KeyArrowUp: 1}, DirUp, true},
		{"right", map[ebiten.Key]int{ebiten.KeyArrowRight: 30}, DirRight, true},
		{"down", map[ebiten.Key]int{ebiten.KeyArrowDown: 30}, DirDown, true},
		{"left", map[ebiten.Key]int{ebiten.KeyArrowLeft: 30}, DirLeft, true},
		{"W", map[ebiten.Key]int{ebiten.KeyW: 1}, DirUp, true},
		{"A", map[ebiten.Key]int{ebiten.KeyA: 1}, DirLeft, true},
		{"S", map[ebiten.Key]int{ebiten.KeyS: 1}, DirDown, true},
		{"D", map[ebiten.Key]int{ebiten.KeyD: 1}, DirRight, true},
		{"newest of both sets wins", map[ebiten.Key]int{ebiten.KeyArrowUp: 30, ebiten.KeyA: 2}, DirLeft, true},
		{"newest wins", map[ebiten.Key]int{ebiten.KeyArrowUp: 30, ebiten.KeyArrowRight: 2}, DirRight, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir, ok := heldDir(func(k ebiten.Key) int { return tt.held[k] })
			if dir != tt.dir || ok != tt.ok {
				t.Fatalf("got %v, %v; want %v, %v", dir, ok, tt.dir, tt.ok)
			}
		})
	}
}

// These are the furthest a medium adventurer can go.
const (
	playerMinX = -4
	playerMaxX = mapWidth*tileSize - 25
	playerMinY = -9
	playerMaxY = mapHeight*tileSize - 32
)

func TestWalk(t *testing.T) {
	tests := []struct {
		name         string
		x, y         float64
		dir          Dir
		wantX, wantY float64
	}{
		{"up", 50, 50, DirUp, 50, 50 - testSpeed},
		{"right", 50, 50, DirRight, 50 + testSpeed, 50},
		{"down", 50, 50, DirDown, 50, 50 + testSpeed},
		{"left", 50, 50, DirLeft, 50 - testSpeed, 50},
		{"stops at top", 50, playerMinY, DirUp, 50, playerMinY},
		{"stops at right", playerMaxX, 50, DirRight, playerMaxX, 50},
		{"stops at bottom", 50, playerMaxY, DirDown, 50, playerMaxY},
		{"stops at left", playerMinX, 50, DirLeft, playerMinX, 50},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewAdventurer(testEntity, tt.x, tt.y)
			p.Walk(tt.dir, true)
			if p.x != tt.wantX || p.y != tt.wantY {
				t.Fatalf("got %v, %v; want %v, %v", p.x, p.y, tt.wantX, tt.wantY)
			}
			if !p.moving {
				t.Fatal("expected the adventurer to be moving")
			}
		})
	}
}

func TestWalkStopsWhenNoKeyIsHeld(t *testing.T) {
	p := NewAdventurer(testEntity, 50, 50)
	p.Walk(DirLeft, true)
	x, y := p.x, p.y
	p.Walk(0, false)
	if p.moving || p.x != x || p.y != y {
		t.Fatalf("expected to stand still at %v, %v, got %+v", x, y, p)
	}
}

func TestWalkUpAndDownKeepFacing(t *testing.T) {
	p := NewAdventurer(testEntity, 50, 50)
	p.Walk(DirLeft, true)
	p.Walk(DirUp, true)
	p.Walk(DirDown, true)
	if p.facing != DirLeft {
		t.Fatalf("expected to keep facing left, got %v", p.facing)
	}
}

func TestWalk_StopsAtTilesThatCannotBeCrossed(t *testing.T) {
	wall := image.Pt(5, 5)
	level := testLevel(nil, wall)
	level.board.tiles[tileIndex(image.Pt(3, 5))].TileProperties = testTiles[testGrass]
	walk := func(from image.Point, dir Dir) image.Point {
		a := adventurerOn(from)
		NewCrowd(level.board, a, nil)
		for range 2 * tileSize {
			a.Walk(dir, true)
		}
		return a.tile()
	}
	for dir, step := range dirSteps {
		if from := wall.Sub(step); walk(from, dir) != from {
			t.Errorf("walked from %v into the wall", from)
		}
	}
	if from := image.Pt(4, 5); walk(from, DirLeft) == from {
		t.Error("grass stopped the adventurer")
	}
	// A change of maps can put it inside a wall.
	if walk(wall, DirRight) == wall {
		t.Error("stuck in the wall")
	}
}
