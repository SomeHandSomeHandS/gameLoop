package game

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"math"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	// entitiesFile is relative to the repo root, like config.json.
	entitiesFile = "entities.json"

	// These are the entities that the game puts on the map.
	playerAdventurer = "Hero"
	startUnit        = "Walker"
	levelEnemy       = "Dummy"
	levelBoss        = "Red Knight"
)

// Size is how big an entity is.
type Size int

// The zero Size is not valid, so that a missing size is noticed.
const (
	SizeVerySmall Size = iota + 1
	SizeSmall
	SizeMedium
	SizeLarge
	SizeVeryLarge
)

// sizes gives each Size its name in the entities file, how much its art is
// scaled when drawn, how much of a tile's capacity it takes up, how much it weighs
// unless the file says otherwise, and how much it counts toward friendlyCap. Keep
// space to multiples of 0.25, which add up without rounding errors. The scale is only for
// looks: everyone stands on one tile, however big they are drawn.
var sizes = map[Size]struct {
	name   string
	scale  float64
	space  float64
	weight float64
	count  int
}{
	SizeVerySmall: {"very small", 0.5, 0.5, 0.5, 1},
	SizeSmall:     {"small", 0.75, 0.75, 0.75, 1},
	SizeMedium:    {"medium", 1, 1, 1, 2},
	SizeLarge:     {"large", 1.5, 1.5, 1.5, 2},
	SizeVeryLarge: {"very large", 2, 2.75, 2.75, 5},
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

// scale is how much the art of an entity of this size is scaled, unless it has its own
// drawScale.
func (s Size) scale() float64 {
	return sizes[s].scale
}

func (s Size) space() float64 {
	return sizes[s].space
}

// count is how much an entity of this size counts toward friendlyCap.
func (s Size) count() int {
	return sizes[s].count
}

// baseWeight is what an entity of this size weighs unless it has its own weight.
func (s Size) baseWeight() float64 {
	return sizes[s].weight
}

// AttackSpeed is how often an entity attacks in one combat phase.
type AttackSpeed int

// The zero AttackSpeed is not valid, so that a missing one is noticed.
const (
	AttackSlow AttackSpeed = iota + 1
	AttackNormal
	AttackFast
)

// attackSpeeds gives each AttackSpeed its name in the entities file, and how many
// steps of combat it takes from one attack to the next. Those have to divide combatSteps evenly.
var attackSpeeds = map[AttackSpeed]struct {
	name  string
	every int
}{
	AttackSlow:   {"slow", 12},
	AttackNormal: {"normal", 6},
	AttackFast:   {"fast", 4},
}

func (s AttackSpeed) String() string {
	if speed, ok := attackSpeeds[s]; ok {
		return speed.name
	}
	return fmt.Sprintf("AttackSpeed(%d)", int(s))
}

// UnmarshalText reads an attack speed by name.
func (s *AttackSpeed) UnmarshalText(text []byte) error {
	for speed, info := range attackSpeeds {
		if info.name == string(text) {
			*s = speed
			return nil
		}
	}
	return fmt.Errorf("unknown attack speed %q", text)
}

// attacks is how many attacks this speed allows in one combat phase.
func (s AttackSpeed) attacks() int {
	return combatSteps / attackSpeeds[s].every
}

// pause is how many ticks someone with this speed takes from one attack to the next.
func (s AttackSpeed) pause() int {
	return attackSpeeds[s].every * stepTicks
}

// attacksIn reports whether someone with this speed attacks in a step of combat. The
// attacks are spread evenly, starting with the first step.
func (s AttackSpeed) attacksIn(step int) bool {
	return step*stepTicks%s.pause() == 0
}

// Stats are what an entity is capable of.
type Stats struct {
	Health  int `json:"health"`
	Armor   int `json:"armor"`
	Defense int `json:"defense"`
	// Speed is how far the entity moves per tick, in screen pixels.
	Speed    float64 `json:"speed"`
	Strength int     `json:"strength"`
	Attack   int     `json:"attack"`
	// AttackSpeed is how often the entity attacks in one combat phase.
	AttackSpeed AttackSpeed `json:"attackSpeed"`
	Size        Size        `json:"size"`
	// Weight is the size's base weight unless the entities file gives another.
	Weight float64 `json:"weight"`
}

// Entity is a character on the map: an Adventurer, a Unit or an Enemy. Each one holds its
// own copy, so changing one's stats leaves the others alone.
type Entity struct {
	Name string `json:"name"`
	Stats

	sprites *Sprites

	// drawScale is how much its art is scaled, or 0 to go by its size.
	drawScale float64

	// hurt is how much of its health it has lost.
	hurt int
	// down is how many ticks ago it lost the last of its health.
	down int
	// recovery is how many ticks it has to wait after an attack before the next one. It isn't
	// used for the attacks of a battle, which come in fixed steps.
	recovery int

	// crowd is everyone that the entity shares the map's tiles with. Without one,
	// there is always room.
	crowd *Crowd

	// x and y are the top-left corner of the sprite's frame, in screen pixels,
	// before scaling it to the entity's size.
	x, y float64

	// shift is how far from x and y it is drawn, to make room for others on the
	// same tile.
	shift offset

	// facing mirrors the sprite when it is DirLeft. The sheet only has art facing
	// right, so every other direction is drawn unmirrored.
	facing Dir
	// moving selects the run animation instead of the idle one.
	moving bool

	// tilesLeft is how many more tiles a unit can move in this main phase. It has no
	// limit until a main phase starts.
	tilesLeft float64

	anim animation
	tick int

	// scene is what is left to play of the entity's part in a battle.
	scene scene
}

// placedAt returns a copy of the entity at x, y, standing idle.
func (e Entity) placedAt(x, y float64) Entity {
	e.x, e.y = x, y
	e.shift = offset{}
	e.facing = DirRight
	e.moving = false
	e.tilesLeft = math.Inf(1)
	e.anim, e.tick = idleAnimation, 0
	e.scene = scene{}
	return e
}

// scale returns how much the entity's art is scaled when drawn. It has nothing to do with the
// space it takes up.
func (e *Entity) scale() float64 {
	if e.drawScale > 0 {
		return e.drawScale
	}
	return e.Size.scale()
}

// healthLeft returns the health that the entity still has.
func (e *Entity) healthLeft() int {
	return e.Health - e.hurt
}

// lose takes up to n health, but no more than there is, and returns how much it took.
func (e *Entity) lose(n int) int {
	n = min(n, e.healthLeft())
	e.hurt += n
	return n
}

// feet returns where the entity stands, in screen pixels.
func (e *Entity) feet() (x, y float64) {
	return e.x + bodyWidth/2, e.y + spriteSize
}

// drawnFeet returns where the entity's feet are drawn, in screen pixels.
func (e *Entity) drawnFeet() (x, y float64) {
	x, y = e.feet()
	return x + e.shift.x, y + e.shift.y
}

// tile returns the tile that the entity stands on. Feet on the line between two
// tiles count as the upper one, so the bottom of the screen is still on the map.
func (e *Entity) tile() image.Point {
	x, y := e.feet()
	return image.Pt(int(x)/tileSize, int(y-1)/tileSize)
}

func (e *Entity) entity() *Entity {
	return e
}

// Animate advances the animation by one tick, starting over from the first frame
// when the entity starts or stops moving. A scene comes before standing and moving.
func (e *Entity) Animate() {
	if e.playScene() {
		return
	}
	anim := idleAnimation
	if e.moving {
		anim = runAnimation
	}
	if anim != e.anim {
		e.anim = anim
		e.tick = 0
		return
	}
	e.tick++
}

// Draw draws the current animation frame at the entity's place. Bigger and
// smaller entities keep their feet in the same place.
func (e *Entity) Draw(screen *ebiten.Image) {
	op := &ebiten.DrawImageOptions{}
	if e.facing == DirLeft {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(bodyWidth, 0)
	}
	scale := e.scale()
	op.GeoM.Translate(-bodyWidth/2, -spriteSize)
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(e.drawnFeet())
	screen.DrawImage(e.sprites.frame(e.anim.row, e.anim.frameAt(e.tick)), op)
}

// Entities are the kinds of character that can be put on the map, by name.
type Entities struct {
	adventurers map[string]Entity
	units       map[string]Entity
	enemies     map[string]Entity

	// recruits are the names of the units that can be recruited, which is all of them, in the
	// order of the file.
	recruits []string
}

// loadEntities reads the adventurers, army units and enemies with their sprite sheets.
// Sprite sheet paths are relative to the file.
func loadEntities(path string) (*Entities, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read entities: %w", err)
	}

	var file struct {
		Adventurers []entityEntry `json:"adventurers"`
		ArmyUnits   []entityEntry `json:"armyUnits"`
		Enemies     []entityEntry `json:"enemies"`
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	// Catch misspelled stats, which would otherwise be left at 0.
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&file); err != nil {
		return nil, fmt.Errorf("parse entities %q: %w", path, err)
	}

	entities := &Entities{}
	if entities.adventurers, err = buildEntities(file.Adventurers, filepath.Dir(path), playerAdventurer); err != nil {
		return nil, fmt.Errorf("invalid adventurers in %q: %w", path, err)
	}
	if entities.units, err = buildEntities(file.ArmyUnits, filepath.Dir(path), startUnit); err != nil {
		return nil, fmt.Errorf("invalid army units in %q: %w", path, err)
	}
	for _, unit := range file.ArmyUnits {
		entities.recruits = append(entities.recruits, unit.Name)
	}
	if entities.enemies, err = buildEntities(file.Enemies, filepath.Dir(path), levelEnemy, levelBoss); err != nil {
		return nil, fmt.Errorf("invalid enemies in %q: %w", path, err)
	}
	return entities, nil
}

// entityEntry is one entity as written in the entities file.
type entityEntry struct {
	Entity
	SpriteSheet string `json:"spriteSheet"`
	// Weight is read here instead of into Stats, to tell a missing one from 0.
	Weight *float64 `json:"weight"`
	// DrawScale is how much the art is scaled, if not by the size's scale.
	DrawScale *float64 `json:"drawScale"`
}

// buildEntities checks the entries and loads their sprite sheets from dir. The
// entities called required have to be among them.
func buildEntities(entries []entityEntry, dir string, required ...string) (map[string]Entity, error) {
	entities := map[string]Entity{}
	for _, entry := range entries {
		e := entry.Entity
		e.Weight = e.Size.baseWeight()
		if entry.Weight != nil {
			e.Weight = *entry.Weight
		}
		if entry.DrawScale != nil {
			if *entry.DrawScale <= 0 {
				return nil, fmt.Errorf("%q has draw scale %v, want more than 0", e.Name, *entry.DrawScale)
			}
			e.drawScale = *entry.DrawScale
		}
		if err := e.check(); err != nil {
			return nil, fmt.Errorf("%q %w", e.Name, err)
		}
		if _, ok := entities[e.Name]; ok {
			return nil, fmt.Errorf("%q is listed twice", e.Name)
		}
		if entry.SpriteSheet == "" {
			return nil, fmt.Errorf("%q has no sprite sheet", e.Name)
		}
		var err error
		e.sprites, err = loadSprites(filepath.Join(dir, entry.SpriteSheet))
		if err != nil {
			return nil, fmt.Errorf("%q: %w", e.Name, err)
		}
		entities[e.Name] = e
	}
	for _, name := range required {
		if _, ok := entities[name]; !ok {
			return nil, fmt.Errorf("%q is missing", name)
		}
	}
	return entities, nil
}

// check reports what is wrong with the entity's name or stats, if anything.
func (e *Entity) check() error {
	switch {
	case e.Name == "":
		return fmt.Errorf("has no name")
	case e.Health <= 0:
		return fmt.Errorf("has health %d, want more than 0", e.Health)
	case e.Speed <= 0:
		return fmt.Errorf("has speed %v, want more than 0", e.Speed)
	case e.Armor < 0 || e.Defense < 0 || e.Strength < 0 || e.Attack < 0:
		return fmt.Errorf("has a negative stat")
	case e.AttackSpeed == 0:
		return fmt.Errorf("has no attack speed")
	case e.Size == 0:
		return fmt.Errorf("has no size")
	case e.Weight <= 0:
		return fmt.Errorf("has weight %v, want more than 0", e.Weight)
	}
	return nil
}
