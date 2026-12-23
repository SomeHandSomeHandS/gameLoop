package game

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const (
	// adventurersFile is relative to the repo root, like config.json.
	adventurersFile = "adventurers.json"

	// These are the adventurers that the game puts on the map.
	playerAdventurer = "Hero"
	walkerAdventurer = "Walker"
)

// Size is how big an adventurer is.
type Size int

// The zero Size is not valid, so that a missing size is noticed.
const (
	SizeVerySmall Size = iota + 1
	SizeSmall
	SizeMedium
	SizeLarge
	SizeVeryLarge
)

// sizes gives each Size its name in the adventurers file and how much its art is
// scaled when drawn.
var sizes = map[Size]struct {
	name  string
	scale float64
}{
	SizeVerySmall: {"very small", 0.5},
	SizeSmall:     {"small", 0.75},
	SizeMedium:    {"medium", 1},
	SizeLarge:     {"large", 1.5},
	SizeVeryLarge: {"very large", 2},
}

func (s Size) String() string {
	if size, ok := sizes[s]; ok {
		return size.name
	}
	return fmt.Sprintf("Size(%d)", int(s))
}

// UnmarshalText reads a size by name.
func (s *Size) UnmarshalText(text []byte) error {
	for size, info := range sizes {
		if info.name == string(text) {
			*s = size
			return nil
		}
	}
	return fmt.Errorf("unknown size %q", text)
}

func (s Size) scale() float64 {
	return sizes[s].scale
}

// Stats are what an adventurer is capable of. Only Speed and Size affect the
// game so far.
type Stats struct {
	Health  int `json:"health"`
	Armor   int `json:"armor"`
	Defense int `json:"defense"`
	// Speed is how far the adventurer moves per tick, in screen pixels.
	Speed    float64 `json:"speed"`
	Strength int     `json:"strength"`
	Attack   int     `json:"attack"`
	Size     Size    `json:"size"`
}

// Adventurer is a character with its own sprite sheet and stats. Every character
// on the map holds its own copy, so changing one's stats leaves the others alone.
type Adventurer struct {
	Name string `json:"name"`
	Stats

	sprites *Sprites
}

// loadAdventurers reads the adventurers and their sprite sheets, by name. Sprite
// sheet paths are relative to the file.
func loadAdventurers(path string) (map[string]Adventurer, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read adventurers: %w", err)
	}

	var file struct {
		Adventurers []struct {
			Adventurer
			SpriteSheet string `json:"spriteSheet"`
		} `json:"adventurers"`
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	// Catch misspelled stats, which would otherwise be left at 0.
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&file); err != nil {
		return nil, fmt.Errorf("parse adventurers %q: %w", path, err)
	}

	adventurers := map[string]Adventurer{}
	for _, entry := range file.Adventurers {
		a := entry.Adventurer
		if err := a.check(); err != nil {
			return nil, fmt.Errorf("invalid adventurers %q: %q %w", path, a.Name, err)
		}
		if _, ok := adventurers[a.Name]; ok {
			return nil, fmt.Errorf("invalid adventurers %q: %q is listed twice", path, a.Name)
		}
		if entry.SpriteSheet == "" {
			return nil, fmt.Errorf("invalid adventurers %q: %q has no sprite sheet", path, a.Name)
		}
		a.sprites, err = loadSprites(filepath.Join(filepath.Dir(path), entry.SpriteSheet))
		if err != nil {
			return nil, fmt.Errorf("adventurer %q: %w", a.Name, err)
		}
		adventurers[a.Name] = a
	}

	for _, name := range []string{playerAdventurer, walkerAdventurer} {
		if _, ok := adventurers[name]; !ok {
			return nil, fmt.Errorf("invalid adventurers %q: %q is missing", path, name)
		}
	}
	return adventurers, nil
}

// check reports what is wrong with the adventurer's name or stats, if anything.
func (a *Adventurer) check() error {
	switch {
	case a.Name == "":
		return fmt.Errorf("has no name")
	case a.Health <= 0:
		return fmt.Errorf("has health %d, want more than 0", a.Health)
	case a.Speed <= 0:
		return fmt.Errorf("has speed %v, want more than 0", a.Speed)
	case a.Armor < 0 || a.Defense < 0 || a.Strength < 0 || a.Attack < 0:
		return fmt.Errorf("has a negative stat")
	case a.Size == 0:
		return fmt.Errorf("has no size")
	}
	return nil
}
