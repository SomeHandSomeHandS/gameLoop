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

var testEntity = Entity{Name: "test", Stats: Stats{Health: 1, Speed: testSpeed, AttackSpeed: attackOnce, Size: SizeMedium}}

// attackOnce is a speed only for tests, which keeps the sums simple.
const attackOnce AttackSpeed = 100

func init() {
	info := attackSpeeds[attackOnce]
	info.name, info.every = "once", combatSteps
	attackSpeeds[attackOnce] = info
}

const validStats = `"health": 7, "armor": 1, "defense": 2, "speed": 1.25, "strength": 3, "attack": 4, "attackSpeed": "fast", "size": "very large"`

// entityJSON returns one entry for an entities file.
func entityJSON(name, sheet, stats string) string {
	return fmt.Sprintf(`{"name": %q, "spriteSheet": %q, %s}`, name, sheet, stats)
}

// writeEntities writes an entities file next to two full sprite sheets of
// different widths, a.png and b.png, and one that is too small, small.png.
func writeEntities(t *testing.T, adventurer string, units ...string) string {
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
	path := filepath.Join(dir, entitiesFile)
	data := `{"adventurers": [` + adventurer + `], "armyUnits": [` + strings.Join(units, ",") + `], "enemies": [` +
		entityJSON(levelEnemy, "a.png", validStats) + "," + entityJSON(levelBoss, "a.png", validStats) + `]}`
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadEntities_Shipped(t *testing.T) {
	if _, err := loadEntities(filepath.Join("..", entitiesFile)); err != nil {
		t.Fatal(err)
	}
}

func TestLoadEntities_OwnSheetAndStats(t *testing.T) {
	entities, err := loadEntities(writeEntities(t,
		entityJSON(playerAdventurer, "a.png", validStats),
		entityJSON(startUnit, "b.png", strings.Replace(validStats, "very large", "small", 1)),
	))
	if err != nil {
		t.Fatal(err)
	}

	hero, unit := entities.adventurers[playerAdventurer], entities.units[startUnit]
	want := Stats{Health: 7, Armor: 1, Defense: 2, Speed: 1.25, Strength: 3, Attack: 4, AttackSpeed: AttackFast, Size: SizeVeryLarge, Weight: 2.75}
	if hero.Stats != want {
		t.Errorf("got %+v, want %+v", hero.Stats, want)
	}
	if unit.Size != SizeSmall {
		t.Errorf("got size %v, want small", unit.Size)
	}
	if a, b := hero.sprites.spriteImage.Bounds().Dx(), unit.sprites.spriteImage.Bounds().Dx(); a != 416 || b != 448 {
		t.Errorf("got sheets %d and %d wide, want 416 and 448", a, b)
	}
}

func TestLoadEntities_Weight(t *testing.T) {
	bases := map[string]float64{
		"very small": 0.5,
		"small":      0.75,
		"medium":     1,
		"large":      1.5,
		"very large": 2.75,
	}
	for size, base := range bases {
		stats := strings.Replace(validStats, "very large", size, 1)
		entities, err := loadEntities(writeEntities(t,
			entityJSON(playerAdventurer, "a.png", stats),
			entityJSON(startUnit, "a.png", stats+`, "weight": 4.5`),
		))
		if err != nil {
			t.Fatal(err)
		}
		if got := entities.adventurers[playerAdventurer].Weight; got != base {
			t.Errorf("%s: got base weight %v, want %v", size, got, base)
		}
		if got := entities.units[startUnit].Weight; got != 4.5 {
			t.Errorf("%s: got weight %v, want its own 4.5", size, got)
		}
	}
}

func TestLoadEntities_DrawScale(t *testing.T) {
	entities, err := loadEntities(writeEntities(t,
		entityJSON(playerAdventurer, "a.png", validStats),
		entityJSON(startUnit, "a.png", validStats+`, "drawScale": 0.8`),
	))
	if err != nil {
		t.Fatal(err)
	}
	hero, unit := entities.adventurers[playerAdventurer], entities.units[startUnit]
	if hero.scale() != SizeVeryLarge.scale() || unit.scale() != 0.8 {
		t.Errorf("got %v and %v, want the size's %v and 0.8", hero.scale(), unit.scale(), SizeVeryLarge.scale())
	}
}

func TestLoadEntities_Invalid(t *testing.T) {
	hero := entityJSON(playerAdventurer, "a.png", validStats)
	unit := func(old, new string) string {
		return entityJSON(startUnit, "a.png", strings.Replace(validStats, old, new, 1))
	}
	tests := map[string][]string{
		"bad JSON":             {"{", unit("", "")},
		"no unit":              {hero},
		"no adventurer":        {"", unit("", "")},
		"name used twice":      {hero, unit("", ""), unit("", "")},
		"no name":              {hero, unit("", ""), entityJSON("", "a.png", validStats)},
		"unknown size":         {hero, unit("very large", "huge")},
		"no size":              {hero, unit(`, "size": "very large"`, "")},
		"unknown attack speed": {hero, unit(`"fast"`, `"very fast"`)},
		"no attack speed":      {hero, unit(`"attackSpeed": "fast", `, "")},
		"misspelled stat":      {hero, unit("armor", "armour")},
		"no health":            {hero, unit(`"health": 7`, `"health": 0`)},
		"no draw scale":        {hero, entityJSON(startUnit, "a.png", validStats+`, "drawScale": 0`)},
		"no speed":             {hero, unit("1.25", "0")},
		"negative stat":        {hero, unit(`"attack": 4`, `"attack": -4`)},
		"no weight":            {hero, unit(`"attack": 4`, `"attack": 4, "weight": 0`)},
		"no sheet":             {hero, entityJSON(startUnit, "", validStats)},
		"missing sheet":        {hero, entityJSON(startUnit, "c.png", validStats)},
		"sheet not image":      {hero, entityJSON(startUnit, entitiesFile, validStats)},
		"sheet too small":      {hero, entityJSON(startUnit, "small.png", validStats)},
	}
	for name, entries := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := loadEntities(writeEntities(t, entries[0], entries[1:]...)); err == nil {
				t.Fatal("expected an error, got nil")
			}
		})
	}
}

func TestWalk_UsesEntitySpeed(t *testing.T) {
	fast := testEntity
	fast.Speed = 2.5
	p := NewAdventurer(fast, 50, 50)
	p.Walk(DirRight, true)
	if p.x != 52.5 {
		t.Errorf("player is at x=%v, want 52.5", p.x)
	}

	// 2.5 doesn't divide a tile evenly, but units still stop on the end point.
	end := image.Pt(3, 2)
	r := NewRoute(testLevel([]image.Point{end}))
	w := NewUnit(fast, image.Pt(0, 0))
	x := w.x
	w.Update(r)
	if w.x-x != 2.5 {
		t.Errorf("unit moved %v, want 2.5", w.x-x)
	}
	for range 5 * ticksPerTile {
		w.Update(r)
	}
	checkStandingOn(t, w, end)
}

func TestWalk_EverySizeStaysOnScreen(t *testing.T) {
	for size, info := range sizes {
		a := testEntity
		a.Size = size
		p := NewAdventurer(a, 100, 100)
		walk := func(dir Dir) {
			for range 2 * mapHeight * tileSize {
				p.Walk(dir, true)
			}
		}
		// The body reaches exactly to each edge.
		walk(DirLeft)
		if got := p.x + 14 - bodyLeft*info.scale; got != 0 {
			t.Errorf("%v: left side at %v", size, got)
		}
		walk(DirRight)
		if got := p.x + 14 + bodyRight*info.scale; got != mapWidth*tileSize {
			t.Errorf("%v: right side at %v", size, got)
		}
		walk(DirUp)
		if got := p.y + 32 - bodyUp*info.scale; got != 0 {
			t.Errorf("%v: top at %v", size, got)
		}
		walk(DirDown)
		if got := p.y + 32; got != mapHeight*tileSize {
			t.Errorf("%v: feet at %v", size, got)
		}
	}
}
