package game

import (
	"encoding/json"
	"os"
	"path/filepath"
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

	// A tile where the two maps differ, so swapped files are caught.
	const x, y = 2, 7
	pos := y*(screenWidth/tileSize) + x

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

	check("cool layer", 244)
	levels.setLevel()
	check("sweet layer", 243)
	// Pressing again stays on the second map.
	levels.setLevel()
	check("sweet layer", 243)
}

func TestInitLevels_MissingFile(t *testing.T) {
	valid := Level{Name: "ok", Layers: [][]int{filledLayer(tilesPerLayer, 1)}}

	for _, present := range []string{startLevelFile, nextLevelFile} {
		dir := t.TempDir()
		writeLevel(t, dir, present, valid)
		if _, err := InitLevels(dir); err == nil {
			t.Fatalf("expected an error when only %s exists, got nil", present)
		}
	}
}

func TestLoadLevel_InvalidJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(path, []byte("{invalid json}"), 0o644); err != nil {
		t.Fatalf("failed to write level file: %v", err)
	}
	if _, err := loadLevel(path); err == nil {
		t.Fatal("expected an error for invalid JSON, got nil")
	}
}

func TestLoadLevel_InvalidLayers(t *testing.T) {
	tests := map[string][][]int{
		"no layers":     nil,
		"short layer":   {filledLayer(tilesPerLayer-1, 1)},
		"long layer":    {filledLayer(tilesPerLayer, 1), filledLayer(tilesPerLayer+1, 1)},
		"negative tile": {filledLayer(tilesPerLayer, -1)},
	}

	for name, layers := range tests {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeLevel(t, dir, "level.json", Level{Name: name, Layers: layers})
			if _, err := loadLevel(filepath.Join(dir, "level.json")); err == nil {
				t.Fatal("expected an error, got nil")
			}
		})
	}
}
