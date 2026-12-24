package game

import (
	"encoding/json"
	"fmt"
	"os"
)

// noTile is the tile number for an empty spot in a layer.
const noTile = 0

// defaultCapacity is the capacity of tiles that don't set their own.
const defaultCapacity = 3

// TileProperties describes one kind of tile, such as grass or house.
type TileProperties struct {
	Name string `json:"name"`
	// SpritePath marks a path for sprites, such as a dirt path. Units keep to
	// these tiles, except when following an adventurer.
	SpritePath bool `json:"spritePath"`
	// CanBecomeSpritePath marks a tile that can be turned into a sprite path,
	// such as grass.
	CanBecomeSpritePath bool `json:"canBecomeSpritePath"`
	// Traversable is false for tiles that nothing can cross, such as a house.
	Traversable bool `json:"traversable"`
	// Capacity is how much space there is for entities. How much each one takes up
	// depends on its size: 1 for medium.
	Capacity float64 `json:"-"`
}

// Tile is one square of the board. Its properties are those of the topmost layer
// that has something there, so a house on grass is a house.
type Tile struct {
	TileProperties
	// Sprites are the tile numbers of the images to draw, bottom layer first.
	Sprites []int
}

// TileSet holds the properties of every tile number that maps can use.
type TileSet map[int]TileProperties

// loadTileSet reads the kinds of tile, each with the tile numbers that show it.
func loadTileSet(path string) (TileSet, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read tiles: %w", err)
	}

	var file struct {
		Tiles []struct {
			TileProperties
			Sprites  []int    `json:"sprites"`
			Capacity *float64 `json:"capacity"`
		} `json:"tiles"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("parse tiles %q: %w", path, err)
	}

	set := TileSet{}
	for _, kind := range file.Tiles {
		if kind.SpritePath && !kind.Traversable {
			return nil, fmt.Errorf("invalid tiles %q: %q is a sprite path but not traversable", path, kind.Name)
		}
		kind.TileProperties.Capacity = defaultCapacity
		if kind.Capacity != nil {
			kind.TileProperties.Capacity = *kind.Capacity
		}
		if kind.TileProperties.Capacity <= 0 {
			return nil, fmt.Errorf("invalid tiles %q: %q has capacity %v, want more than 0", path, kind.Name, kind.TileProperties.Capacity)
		}
		for _, n := range kind.Sprites {
			if n <= noTile {
				return nil, fmt.Errorf("invalid tiles %q: %q has tile number %d, want 1 or more", path, kind.Name, n)
			}
			if other, ok := set[n]; ok {
				return nil, fmt.Errorf("invalid tiles %q: tile number %d is in both %q and %q", path, n, other.Name, kind.Name)
			}
			set[n] = kind.TileProperties
		}
	}
	return set, nil
}
