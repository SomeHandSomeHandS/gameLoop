package game

import (
	"image"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBoard_ShippedMapProperties(t *testing.T) {
	levels, err := InitLevels(shippedLevelsDir)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		at   image.Point
		want Tile
	}{
		{image.Pt(0, 0), Tile{TileProperties{Name: "grass", CanBecomeSpritePath: true, Traversable: true, Capacity: 3}, []int{243}}},
		{image.Pt(8, 7), Tile{TileProperties{Name: "dirt path", SpritePath: true, Traversable: true, Capacity: 3}, []int{243, 242}}},
		{image.Pt(5, 1), Tile{TileProperties{Name: "house", Capacity: 3}, []int{243, 26}}},
		{image.Pt(5, 6), Tile{TileProperties{Name: "flowers", Capacity: 3}, []int{243, 303}}},
	}
	// The first two maps have the house in about the same place.
	for _, level := range []*Level{levels.current, levels.next[0]} {
		for _, tt := range tests {
			got, ok := level.board.Tile(tt.at)
			if !ok || got.TileProperties != tt.want.TileProperties || !slices.Equal(got.Sprites, tt.want.Sprites) {
				t.Errorf("%s: tile at %v is %+v, want %+v", level.Name, tt.at, got, tt.want)
			}
		}
	}
}

func TestBoard_OffMap(t *testing.T) {
	board := testLevel(nil).board
	for _, p := range []image.Point{{X: -1, Y: 0}, {X: 0, Y: mapHeight}} {
		if _, ok := board.Tile(p); ok || board.SpritePath(p) {
			t.Errorf("%v is off the map but has a tile", p)
		}
	}
}

func TestLoadTileSet_Invalid(t *testing.T) {
	tests := map[string]string{
		"bad JSON":          `{invalid json}`,
		"number used twice": `{"tiles": [{"name": "a", "sprites": [1]}, {"name": "b", "sprites": [1]}]}`,
		"empty number":      `{"tiles": [{"name": "a", "sprites": [0]}]}`,
		"solid path":        `{"tiles": [{"name": "a", "sprites": [1], "spritePath": true}]}`,
		"no capacity":       `{"tiles": [{"name": "a", "sprites": [1], "capacity": 0}]}`,
	}
	for name, data := range tests {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), tilesFile)
			if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := loadTileSet(path); err == nil {
				t.Fatal("expected an error, got nil")
			}
		})
	}
}
