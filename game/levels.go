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
	// tilesFile gives the properties of the tiles that all the maps use.
	tilesFile = "tiles.json"

	tilesPerLayer = (screenWidth / tileSize) * (screenHeight / tileSize)
)

// Level is one map. Each layer lists its tile indexes row by row, and layers
// are drawn in order, so later ones appear on top.
type Level struct {
	Name   string  `json:"name"`
	Layers [][]int `json:"layers"`

	// Starts and Ends are the tiles that walkers set off from and head for,
	// counted from 0 at the top left.
	Starts []image.Point `json:"starts"`
	Ends   []image.Point `json:"ends"`

	// board is built from the layers when the level loads.
	board *Board
}

// Levels holds the loaded maps and tracks which one is showing.
type Levels struct {
	current *Level
	next    *Level
}

// InitLevels loads every map from dir and shows the starting one.
func InitLevels(dir string) (*Levels, error) {
	set, err := loadTileSet(filepath.Join(dir, tilesFile))
	if err != nil {
		return nil, err
	}
	start, err := loadLevel(filepath.Join(dir, startLevelFile), set)
	if err != nil {
		return nil, err
	}
	next, err := loadLevel(filepath.Join(dir, nextLevelFile), set)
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

func loadLevel(path string, set TileSet) (*Level, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read level: %w", err)
	}

	level := &Level{}
	if err := json.Unmarshal(data, level); err != nil {
		return nil, fmt.Errorf("parse level %q: %w", path, err)
	}
	if err := level.init(set); err != nil {
		return nil, fmt.Errorf("invalid level %q: %w", path, err)
	}

	return level, nil
}

// init checks the level and builds its board.
func (l *Level) init(set TileSet) error {
	if len(l.Layers) == 0 {
		return fmt.Errorf("no layers")
	}
	board, err := NewBoard(l.Layers, set)
	if err != nil {
		return err
	}
	l.board = board

	if len(l.Starts) > 0 && len(l.Ends) == 0 {
		return fmt.Errorf("has start points but no end points")
	}
	for _, p := range slices.Concat(l.Starts, l.Ends) {
		if !onMap(p) {
			return fmt.Errorf("start or end point %v is off the map", p)
		}
		if !board.Traversable(p) {
			return fmt.Errorf("start or end point %v is on a tile that is not traversable", p)
		}
	}
	return nil
}
