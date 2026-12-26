package game

import (
	"encoding/json"
	"errors"
	"image"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Tests run from the game directory, so the shipped maps are one level up.
var shippedLevelsDir = filepath.Join("..", levelsDir)

func writeLevel(t *testing.T, dir, file string, level Level) {
	t.Helper()
	data, err := json.Marshal(level)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, file), data, 0o644); err != nil {
		t.Fatalf("failed to write level file: %v", err)
	}
}

// shippedTiles loads the tile properties that the shipped maps use.
func shippedTiles(t *testing.T) TileSet {
	t.Helper()
	set, err := loadTileSet(filepath.Join(shippedLevelsDir, tilesFile))
	if err != nil {
		t.Fatal(err)
	}
	return set
}

func filledLayer(size, tile int) []int {
	layer := make([]int, size)
	for i := range layer {
		layer[i] = tile
	}
	return layer
}

func TestInitLevels_ShippedMaps(t *testing.T) {
	levels, err := InitLevels(shippedLevelsDir)
	if err != nil {
		t.Fatalf("InitLevels returned error: %v", err)
	}

	// A tile where the cool and sweet maps differ, so swapped files are caught.
	const x, y = 2, 7
	pos := y*(boardWidth/tileSize) + x

	check := func(name string, tile int) {
		t.Helper()
		if levels.current.Name != name {
			t.Fatalf("expected level %q, got %q", name, levels.current.Name)
		}
		if len(levels.current.Layers) != 2 {
			t.Fatalf("expected 2 layers, got %d", len(levels.current.Layers))
		}
		if got := levels.current.Layers[0][pos]; got != tile {
			t.Fatalf("expected tile %d at (%d,%d), got %d", tile, x, y, got)
		}
	}

	check("simple layer", 243)
	levels.setLevel()
	check("cool layer", 244)
	levels.setLevel()
	check("sweet layer", 243)
	levels.setLevel()
	check("house layer", 243)
	// Pressing again stays on the last map.
	levels.setLevel()
	check("house layer", 243)
}

func TestHouseLevel_EveryStartLeadsToTheDoor(t *testing.T) {
	level, err := loadLevel(filepath.Join(shippedLevelsDir, "house.json"), shippedTiles(t))
	if err != nil {
		t.Fatal(err)
	}

	bottom := mapHeight - 1
	starts := []image.Point{{X: 0, Y: bottom}, {X: 7, Y: bottom}, {X: 14, Y: bottom}}
	if !slices.Equal(level.Starts, starts) {
		t.Fatalf("got starts %v, want %v", level.Starts, starts)
	}
	if len(level.Ends) != 1 {
		t.Fatalf("got %d end points, want 1", len(level.Ends))
	}
	door := level.Ends[0]
	if above, _ := level.board.Tile(door.Add(dirSteps[DirUp])); above.Name != "house" {
		t.Fatalf("tile above the end point is %q, want house", above.Name)
	}

	route := NewRoute(level)
	for _, w := range NewUnits(testEntity, level.Starts) {
		updateTimes(t, w, route, tilesPerLayer*ticksPerTile)
		checkStandingOn(t, w, door)
	}
}

func TestSimpleLevel_OnePathToTheGuardedDoor(t *testing.T) {
	g := newGameOn(t, "simple layer")
	level := g.levels.current

	door := image.Pt(7, 5)
	if want := []image.Point{{X: 7, Y: mapHeight - 1}}; !slices.Equal(level.Starts, want) {
		t.Errorf("got starts %v, want %v", level.Starts, want)
	}
	if want := []image.Point{door}; !slices.Equal(level.Ends, want) {
		t.Errorf("got ends %v, want %v", level.Ends, want)
	}
	if above, _ := level.board.Tile(door.Add(dirSteps[DirUp])); above.Name != "house" {
		t.Errorf("tile above the end point is %q, want house", above.Name)
	}

	// Below the doorstep, the path is one tile wide.
	for y := door.Y + 1; y < mapHeight; y++ {
		for x := range mapWidth {
			if got, want := level.board.SpritePath(image.Pt(x, y)), x == door.X; got != want {
				t.Errorf("sprite path at (%d,%d) is %v, want %v", x, y, got, want)
			}
		}
	}

	if !g.boss.holds(door) {
		t.Errorf("boss doesn't hold the end point %v", door)
	}
	armies := enemyArmies(g.enemies)
	if len(armies) != 2 || len(armies[1]) != 3 {
		t.Fatalf("got %d enemy armies, want the boss and an army of 3", len(armies))
	}
	for _, r := range armies[1] {
		if r.entity().Size != SizeMedium || !g.boss.touches(r.standsOn()) || r.standsOn().Y <= g.boss.on.Y {
			t.Errorf("guard %d isn't medium and in front of the boss", r.position)
		}
	}
	if len(g.units) != 1 {
		t.Errorf("got %d units, want 1", len(g.units))
	}
}

func TestInitLevels_MissingFile(t *testing.T) {
	files := append([]string{tilesFile}, levelFiles...)
	for _, missing := range files {
		dir := t.TempDir()
		for _, file := range files {
			if file == missing {
				continue
			}
			data, err := os.ReadFile(filepath.Join(shippedLevelsDir, file))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, file), data, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := InitLevels(dir); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("without %s: got error %v, want a missing file", missing, err)
		}
	}
}

func TestLoadLevel_InvalidJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(path, []byte("{invalid json}"), 0o644); err != nil {
		t.Fatalf("failed to write level file: %v", err)
	}
	if _, err := loadLevel(path, testTiles); err == nil {
		t.Fatal("expected an error for invalid JSON, got nil")
	}
}

func TestLoadLevel_InvalidLayers(t *testing.T) {
	tests := map[string][][]int{
		"no layers":     nil,
		"short layer":   {filledLayer(tilesPerLayer-1, 1)},
		"long layer":    {filledLayer(tilesPerLayer, 1), filledLayer(tilesPerLayer+1, 1)},
		"negative tile": {filledLayer(tilesPerLayer, -1)},
		"unknown tile":  {filledLayer(tilesPerLayer, 3)},
	}

	for name, layers := range tests {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeLevel(t, dir, "level.json", Level{Name: name, Layers: layers})
			if _, err := loadLevel(filepath.Join(dir, "level.json"), testTiles); err == nil {
				t.Fatal("expected an error, got nil")
			}
		})
	}
}
