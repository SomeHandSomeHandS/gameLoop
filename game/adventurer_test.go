package game

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testSpeed = 1

var testAdventurer = Adventurer{Name: "test", Stats: Stats{Health: 1, Speed: testSpeed, Size: SizeMedium}}

const validStats = `"health": 7, "armor": 1, "defense": 2, "speed": 1.25, "strength": 3, "attack": 4, "size": "very large"`

// adventurerJSON returns one entry for an adventurers file.
func adventurerJSON(name, sheet, stats string) string {
	return fmt.Sprintf(`{"name": %q, "spriteSheet": %q, %s}`, name, sheet, stats)
}

// writeAdventurers writes an adventurers file next to two full sprite sheets of
// different widths, a.png and b.png, and one that is too small, small.png.
func writeAdventurers(t *testing.T, entries ...string) string {
	t.Helper()
	dir := t.TempDir()
	for name, width := range map[string]int{"a.png": 416, "b.png": 448, "small.png": 32} {
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, image.NewRGBA(image.Rect(0, 0, width, 256))); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(dir, adventurersFile)
	data := `{"adventurers": [` + strings.Join(entries, ",") + `]}`
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadAdventurers_Shipped(t *testing.T) {
	if _, err := loadAdventurers(filepath.Join("..", adventurersFile)); err != nil {
		t.Fatal(err)
	}
}

func TestLoadAdventurers_OwnSheetAndStats(t *testing.T) {
	adventurers, err := loadAdventurers(writeAdventurers(t,
		adventurerJSON(playerAdventurer, "a.png", validStats),
		adventurerJSON(walkerAdventurer, "b.png", strings.Replace(validStats, "very large", "small", 1)),
	))
	if err != nil {
		t.Fatal(err)
	}

	hero, walker := adventurers[playerAdventurer], adventurers[walkerAdventurer]
	want := Stats{Health: 7, Armor: 1, Defense: 2, Speed: 1.25, Strength: 3, Attack: 4, Size: SizeVeryLarge}
	if hero.Stats != want {
		t.Errorf("got %+v, want %+v", hero.Stats, want)
	}
	if walker.Size != SizeSmall {
		t.Errorf("got size %v, want small", walker.Size)
	}
	if a, b := hero.sprites.spriteImage.Bounds().Dx(), walker.sprites.spriteImage.Bounds().Dx(); a != 416 || b != 448 {
		t.Errorf("got sheets %d and %d wide, want 416 and 448", a, b)
	}
}

func TestLoadAdventurers_Invalid(t *testing.T) {
	hero := adventurerJSON(playerAdventurer, "a.png", validStats)
	walker := func(old, new string) string {
		return adventurerJSON(walkerAdventurer, "a.png", strings.Replace(validStats, old, new, 1))
	}
	tests := map[string][]string{
		"bad JSON":        {"{"},
		"no walker":       {hero},
		"name used twice": {hero, hero, walker("", "")},
		"no name":         {hero, walker("", ""), adventurerJSON("", "a.png", validStats)},
		"unknown size":    {hero, walker("very large", "huge")},
		"no size":         {hero, walker(`, "size": "very large"`, "")},
		"misspelled stat": {hero, walker("armor", "armour")},
		"no health":       {hero, walker(`"health": 7`, `"health": 0`)},
		"no speed":        {hero, walker("1.25", "0")},
		"negative stat":   {hero, walker(`"attack": 4`, `"attack": -4`)},
		"no sheet":        {hero, adventurerJSON(walkerAdventurer, "", validStats)},
		"missing sheet":   {hero, adventurerJSON(walkerAdventurer, "c.png", validStats)},
		"sheet not image": {hero, adventurerJSON(walkerAdventurer, adventurersFile, validStats)},
		"sheet too small": {hero, adventurerJSON(walkerAdventurer, "small.png", validStats)},
	}
	for name, entries := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := loadAdventurers(writeAdventurers(t, entries...)); err == nil {
				t.Fatal("expected an error, got nil")
			}
		})
	}
}

func TestWalk_UsesAdventurerSpeed(t *testing.T) {
	fast := testAdventurer
	fast.Speed = 2.5
	p := NewPlayer(fast, 50, 50)
	p.Walk(DirRight, true)
	if p.x != 52.5 {
		t.Errorf("player is at x=%v, want 52.5", p.x)
	}

	// 2.5 doesn't divide a tile evenly, but walkers still stop on the end point.
	end := image.Pt(3, 2)
	r := NewRoute(testLevel([]image.Point{end}))
	w := NewWalker(fast, image.Pt(0, 0))
	x := w.sprite.x
	w.Update(r)
	if w.sprite.x-x != 2.5 {
		t.Errorf("walker moved %v, want 2.5", w.sprite.x-x)
	}
	for range 5 * ticksPerTile {
		w.Update(r)
	}
	checkStandingOn(t, w, end)
}

func TestWalk_EverySizeStaysOnScreen(t *testing.T) {
	for size, info := range sizes {
		a := testAdventurer
		a.Size = size
		p := NewPlayer(a, 100, 100)
		walk := func(dir Dir) {
			for range 2 * screenWidth {
				p.Walk(dir, true)
			}
		}
		// The body reaches exactly to each edge.
		walk(DirLeft)
		if got := p.x + 14 - bodyLeft*info.scale; got != 0 {
			t.Errorf("%v: left side at %v", size, got)
		}
		walk(DirRight)
		if got := p.x + 14 + bodyRight*info.scale; got != screenWidth {
			t.Errorf("%v: right side at %v", size, got)
		}
		walk(DirUp)
		if got := p.y + 32 - bodyUp*info.scale; got != 0 {
			t.Errorf("%v: top at %v", size, got)
		}
		walk(DirDown)
		if got := p.y + 32; got != screenHeight {
			t.Errorf("%v: feet at %v", size, got)
		}
	}
}
