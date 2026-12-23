package game

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// adventurerOn returns an adventurer standing on tile.
func adventurerOn(tile image.Point) *Adventurer {
	x, y := unitPosition(tile)
	return NewAdventurer(testEntity, x, y)
}

func lead(a *Adventurer, r *Route, ticks int) {
	for range ticks {
		a.LeadArmy(r)
	}
}

func TestRecruit(t *testing.T) {
	a, b := adventurerOn(image.Pt(5, 5)), adventurerOn(image.Pt(7, 5))
	near, far := NewUnit(testEntity, image.Pt(5, 9)), NewUnit(testEntity, image.Pt(5, 10))
	units := []*Unit{near, far}

	a.Recruit(units)
	a.Recruit(units)
	if len(a.army.units) != 1 || a.army.units[0] != near || near.leader != a {
		t.Fatalf("got army %v, want only the near unit, once", a.army.units)
	}
	if far.leader != nil {
		t.Fatal("recruited a unit out of reach")
	}

	b.Recruit(units)
	if len(b.army.units) != 0 || near.leader != a {
		t.Fatal("took a unit from another adventurer's army")
	}
}

func TestCommand_OnlyOwnArmy(t *testing.T) {
	end := image.Pt(14, 14)
	r := NewRoute(testLevel([]image.Point{end}))
	a, b := adventurerOn(image.Pt(3, 3)), adventurerOn(image.Pt(3, 10))
	ua, ub := NewUnit(testEntity, image.Pt(3, 4)), NewUnit(testEntity, image.Pt(3, 11))
	a.Recruit([]*Unit{ua, ub})
	b.Recruit([]*Unit{ua, ub})

	b.Command(CommandStop)
	a.Command(CommandMarch)
	lead(a, r, 30*ticksPerTile)
	lead(b, r, 30*ticksPerTile)
	checkStandingOn(t, ua, end)
	checkStandingOn(t, ub, image.Pt(3, 11))
}

func TestArmy_FollowsInLine(t *testing.T) {
	r := NewRoute(testLevel(nil))
	for _, tt := range []struct {
		command Command
		heading Dir
		want    [2]image.Point
	}{
		{CommandFollowBehind, DirRight, [2]image.Point{{X: 6, Y: 7}, {X: 5, Y: 7}}},
		{CommandFollowBehind, DirUp, [2]image.Point{{X: 7, Y: 8}, {X: 7, Y: 9}}},
		{CommandFollowInFront, DirRight, [2]image.Point{{X: 8, Y: 7}, {X: 9, Y: 7}}},
		{CommandFollowInFront, DirDown, [2]image.Point{{X: 7, Y: 8}, {X: 7, Y: 9}}},
	} {
		a := adventurerOn(image.Pt(7, 7))
		a.heading = tt.heading
		units := []*Unit{NewUnit(testEntity, image.Pt(7, 5)), NewUnit(testEntity, image.Pt(9, 7))}
		a.Recruit(units)
		a.Command(tt.command)
		lead(a, r, 10*ticksPerTile)
		for i, u := range units {
			checkStandingOn(t, u, tt.want[i])
		}
	}
}

func TestArmy_FollowsMovingAdventurer(t *testing.T) {
	r := NewRoute(testLevel(nil))
	a := adventurerOn(image.Pt(3, 7))
	u := NewUnit(testEntity, image.Pt(2, 7))
	a.Recruit([]*Unit{u})
	for range 5 * ticksPerTile {
		a.Walk(DirRight, true)
		a.LeadArmy(r)
	}
	a.Walk(0, false)
	lead(a, r, 2*ticksPerTile)
	checkStandingOn(t, u, image.Pt(7, 7))
}

func TestArmy_FasterUnitsRunSteadily(t *testing.T) {
	r := NewRoute(testLevel(nil))
	for _, command := range []Command{CommandFollowBehind, CommandFollowInFront} {
		a := adventurerOn(image.Pt(1, 7))
		a.Speed = 1.5
		fast := testEntity
		fast.Speed = 2
		u := NewUnit(fast, image.Pt(0, 7))
		a.Recruit([]*Unit{u})
		a.Command(command)
		for tick := range 100 {
			a.Walk(DirRight, true)
			a.LeadArmy(r)
			// The first tiles are for getting into place.
			if tick > 3*ticksPerTile && !u.moving {
				t.Fatalf("%v: unit stopped at tick %d while the adventurer was walking", command, tick)
			}
		}
	}
}

func TestArmy_KeepsToSpritePath(t *testing.T) {
	// The path is one column, and the adventurer stands on the grass beside it.
	level := testLevel(nil)
	for i := range tilesPerLayer {
		if tileAt(i).X != 5 {
			level.Layers[0][i] = testGrass
		}
	}
	if err := level.init(testTiles); err != nil {
		t.Fatal(err)
	}
	r := NewRoute(level)
	a := adventurerOn(image.Pt(7, 7))
	units := []*Unit{NewUnit(testEntity, image.Pt(5, 6)), NewUnit(testEntity, image.Pt(5, 7))}
	a.Recruit(units)
	for range 10 * ticksPerTile {
		a.LeadArmy(r)
		for _, u := range units {
			if r.Blocked(u.tile()) {
				t.Fatalf("unit left the path at %v", u.tile())
			}
		}
	}
	if units[0].tile() == units[1].tile() {
		t.Fatal("both units stand on the same tile")
	}
}

func TestArmy_StopsWhereItIsAndCarriesOn(t *testing.T) {
	end := image.Pt(8, 0)
	r := NewRoute(testLevel([]image.Point{end}))
	a := adventurerOn(image.Pt(1, 0))
	u := NewUnit(testEntity, image.Pt(0, 0))
	a.Recruit([]*Unit{u})
	a.Command(CommandMarch)
	lead(a, r, ticksPerTile/2)

	a.Command(CommandStop)
	x := u.x
	lead(a, r, ticksPerTile)
	if u.x != x || u.moving {
		t.Fatalf("unit went from x=%v to %v after stopping, moving=%v", x, u.x, u.moving)
	}

	a.Command(CommandMarch)
	lead(a, r, 10*ticksPerTile)
	checkStandingOn(t, u, end)
}

func TestShippedUnitIsFasterThanAdventurer(t *testing.T) {
	entities, err := loadEntities("../" + entitiesFile)
	if err != nil {
		t.Fatal(err)
	}
	hero, unit := entities.adventurers[playerAdventurer], entities.units[startUnit]
	if unit.Speed <= hero.Speed {
		t.Fatalf("units have speed %v, so they can't get in front of an adventurer with speed %v", unit.Speed, hero.Speed)
	}
}

func TestPressedCommand(t *testing.T) {
	for key, want := range commandKeys {
		got, ok := pressedCommand(func(k ebiten.Key) bool { return k == key })
		if !ok || got != want {
			t.Errorf("%v: got %v, %v; want %v", key, got, ok, want)
		}
	}
	if _, ok := pressedCommand(func(ebiten.Key) bool { return false }); ok {
		t.Error("got a command without a key")
	}
}
