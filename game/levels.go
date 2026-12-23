package game

import (
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
)

const (
	// levelsDir is relative to the repo root, like config.json and the sprite sheet.
	levelsDir = "levels"

	startLevelFile = "cool.json"
	nextLevelFile  = "sweet.json"

	tilesPerLayer = (screenWidth / tileSize) * (screenHeight / tileSize)
)

// Level is one map. Each layer lists its tile indexes row by row, and layers
// are drawn in order, so later ones appear on top.
type Level struct {
	Name   string  `json:"name"`
	Layers [][]int `json:"layers"`

	// SolidTiles lists the tile indexes that walkers have to go around.
	SolidTiles []int `json:"solidTiles"`
	// Starts and Ends are the tiles that walkers set off from and head for,
	// counted from 0 at the top left.
	Starts []image.Point `json:"starts"`
	Ends   []image.Point `json:"ends"`
}

// Levels holds the loaded maps and tracks which one is showing.
type Levels struct {
	current *Level
	next    *Level
}

// InitLevels loads every map from dir and shows the starting one.
func InitLevels(dir string) (*Levels, error) {
	start, err := loadLevel(filepath.Join(dir, startLevelFile))
	if err != nil {
		return nil, err
	}
	next, err := loadLevel(filepath.Join(dir, nextLevelFile))
	if err != nil {
		return nil, err
	}

	return &Levels{current: start, next: next}, nil
}

// setLevel switches to the second map.
func (l *Levels) setLevel() {
	// testing a button push to change level
	l.current = l.next
}

func loadLevel(path string) (*Level, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read level: %w", err)
	}

	level := &Level{}
	if err := json.Unmarshal(data, level); err != nil {
		return nil, fmt.Errorf("parse level %q: %w", path, err)
	}
	if err := level.validate(); err != nil {
		return nil, fmt.Errorf("invalid level %q: %w", path, err)
	}

	return level, nil
}

func (l *Level) validate() error {
	if len(l.Layers) == 0 {
		return fmt.Errorf("no layers")
	}
	for i, layer := range l.Layers {
		if len(layer) != tilesPerLayer {
			return fmt.Errorf("layer %d has %d tiles, want %d", i, len(layer), tilesPerLayer)
		}
		for j, tile := range layer {
			if tile < 0 {
				return fmt.Errorf("layer %d has negative tile %d at position %d", i, tile, j)
			}
		}
	}
	if len(l.Starts) > 0 && len(l.Ends) == 0 {
		return fmt.Errorf("has start points but no end points")
	}
	for _, p := range slices.Concat(l.Starts, l.Ends) {
		if !onMap(p) {
			return fmt.Errorf("start or end point %v is off the map", p)
		}
		if l.solid(p) {
			return fmt.Errorf("start or end point %v is on a solid tile", p)
		}
	}
	return nil
}

// solid reports whether any layer has a solid tile at p.
func (l *Level) solid(p image.Point) bool {
	for _, layer := range l.Layers {
		if slices.Contains(l.SolidTiles, layer[tileIndex(p)]) {
			return true
		}
	}
	return false
}
