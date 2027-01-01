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

	// tilesFile gives the properties of the tiles that all the maps use.
	tilesFile = "tiles.json"

	// defaultMapSize is how many tiles wide and high a map is if its file doesn't say.
	defaultMapSize = 15
)

// levelFiles lists the maps in the order they are played.
var levelFiles = []string{"split.json", "simple.json", "cool.json", "sweet.json", "house.json"}

// Level is one map. Each layer lists its tile indexes row by row, and layers
// are drawn in order, so later ones appear on top.
type Level struct {
	Name string `json:"name"`

	// Width and Height are how many tiles the map has, or 0 for defaultMapSize. They can't be more
	// than mapWidth and mapHeight.
	Width  int `json:"width"`
	Height int `json:"height"`

	Layers [][]int `json:"layers"`

	// Hero is the tile that the adventurer starts on. Without it, the adventurer keeps its place
	// from the last map, if this one is big enough for that.
	Hero *image.Point `json:"hero"`

	// Starts and Ends are the tiles that units set off from and head for,
	// counted from 0 at the top left.
	Starts []image.Point `json:"starts"`
	Ends   []image.Point `json:"ends"`

	// Enemies are the sprite path tiles that enemies stand on. A tile is listed once for
	// each enemy on it.
	Enemies []image.Point `json:"enemies"`

	// Boss is the tile that the boss stands on, or nil if the map has no boss.
	Boss *image.Point `json:"boss"`
	// MoreBosses are the tiles of other bosses of the same kind. They don't matter for the waves.
	MoreBosses []image.Point `json:"moreBosses"`
	// WaveTurns is how many turns apart new units set off from the start points while
	// the boss is standing. With 0, only the first ones do.
	WaveTurns int `json:"waveTurns"`

	// board is built from the layers when the level loads.
	board *Board
}

// Levels holds the loaded maps and tracks which one is showing.
type Levels struct {
	current *Level
	// next holds the maps still to come, in order.
	next []*Level
}

// InitLevels loads every map from dir and shows the first one.
func InitLevels(dir string) (*Levels, error) {
	set, err := loadTileSet(filepath.Join(dir, tilesFile))
	if err != nil {
		return nil, err
	}

	levels := make([]*Level, len(levelFiles))
	for i, file := range levelFiles {
		levels[i], err = loadLevel(filepath.Join(dir, file), set)
		if err != nil {
			return nil, err
		}
	}

	return &Levels{current: levels[0], next: levels[1:]}, nil
}

// setLevel switches to the next map. It stays on the last one.
func (l *Levels) setLevel() {
	// testing a button push to change level
	if len(l.next) > 0 {
		l.current, l.next = l.next[0], l.next[1:]
	}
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

// size returns how many tiles wide and high the map is.
func (l *Level) size() image.Point {
	size := image.Pt(l.Width, l.Height)
	if size.X == 0 {
		size.X = defaultMapSize
	}
	if size.Y == 0 {
		size.Y = defaultMapSize
	}
	return size
}

// init checks the level and builds its board.
func (l *Level) init(set TileSet) error {
	if len(l.Layers) == 0 {
		return fmt.Errorf("no layers")
	}
	board, err := NewBoard(l.Layers, l.size(), set)
	if err != nil {
		return err
	}
	l.board = board

	if len(l.Starts) > 0 && len(l.Ends) == 0 {
		return fmt.Errorf("has start points but no end points")
	}
	for _, p := range slices.Concat(l.Starts, l.Ends) {
		if !board.contains(p) {
			return fmt.Errorf("start or end point %v is off the map", p)
		}
		if !board.SpritePath(p) {
			return fmt.Errorf("start or end point %v is not on a sprite path", p)
		}
	}
	if l.Hero != nil && !board.Traversable(*l.Hero) {
		return fmt.Errorf("adventurer can't stand on %v", *l.Hero)
	}
	for _, p := range l.Enemies {
		if !board.SpritePath(p) {
			return fmt.Errorf("enemy at %v is not on a sprite path", p)
		}
		if slices.Contains(l.Starts, p) {
			return fmt.Errorf("enemy at %v is on a start point", p)
		}
	}
	bosses := l.bosses()
	for i, p := range bosses {
		if !board.SpritePath(p) {
			return fmt.Errorf("boss at %v is not on a sprite path", p)
		}
		if slices.Contains(l.Starts, p) || slices.Contains(l.Enemies, p) || slices.Contains(bosses[:i], p) {
			return fmt.Errorf("boss at %v is on a start point, an enemy or another boss", p)
		}
	}
	if l.WaveTurns < 0 {
		return fmt.Errorf("has %d turns between waves, want 0 or more", l.WaveTurns)
	}
	if l.WaveTurns > 0 && l.Boss == nil {
		return fmt.Errorf("has waves but no boss")
	}
	return nil
}

// bosses returns the tiles of all the bosses, with Boss first if there is one.
func (l *Level) bosses() []image.Point {
	if l.Boss == nil {
		return l.MoreBosses
	}
	return append([]image.Point{*l.Boss}, l.MoreBosses...)
}

// checkRoom checks that the level's enemies fit on their tiles, given what kinds they are.
func (l *Level) checkRoom(enemy, boss Entity) error {
	enemies := NewEnemies(enemy, l.Enemies)
	for _, p := range l.bosses() {
		enemies = append(enemies, NewBoss(boss, p))
	}
	crowd := &Crowd{board: l.board}
	crowd.addEnemies(enemies)
	for i, used := range crowd.used(nil, false) {
		if capacity := l.board.tiles[i].Capacity; used > capacity {
			return fmt.Errorf("enemies at %v take up %v space, but the tile has %v", tileAt(i), used, capacity)
		}
	}
	return nil
}
