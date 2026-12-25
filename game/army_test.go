package game

import (
	"image"
	"math"
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// adventurerOn returns an adventurer standing on tile.
func adventurerOn(tile image.Point) *Adventurer {
	x, y := unitPosition(tile)
	return NewAdventurer(testEntity, x, y)
}

// giveArmy puts units in a new army of the adventurer, with a command.
func giveArmy(a *Adventurer, command Command, units ...*Unit) *Army {
	army := &Army{leader: a, number: a.freeNumber(), units: units, command: command}
	for _, u := range units {
		u.army = army
	}
	a.armies = append(a.armies, army)
	a.active = army
	return army
}

func lead(a *Adventurer, r *Route, ticks int) {
	for range ticks {
		a.LeadArmies(r, r)
	}
}

func TestRecruit(t *testing.T) {
	a, b := adventurerOn(image.Pt(5, 5)), adventurerOn(image.Pt(7, 5))
	near, far := NewUnit(testEntity, image.Pt(5, 9)), NewUnit(testEntity, image.Pt(5, 10))
	units := []*Unit{near, far}

	a.Recruit(units)
	a.Recruit(units)
	if len(a.armies) != 1 || !slices.Equal(a.armies[0].units, []*Unit{near}) || near.army != a.attached() {
		t.Fatalf("got armies %v, want one with only the near unit, once", a.armies)
	}
	if far.army != nil {
		t.Fatal("recruited a unit out of reach")
	}

	b.Recruit(units)
	if len(b.armies) != 0 || near.army != a.armies[0] {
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
		a.LeadArmies(r, r)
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
			a.LeadArmies(r, r)
			// The first tiles are for getting into place.
			if tick > 3*ticksPerTile && !u.moving {
				t.Fatalf("%v: unit stopped at tick %d while the adventurer was walking", command, tick)
			}
		}
	}
}

func TestArmy_MovesAtSlowestSpeed(t *testing.T) {
	r := NewRoute(testLevel([]image.Point{{X: 14, Y: 7}}))
	for _, command := range []Command{CommandFollowBehind, CommandFollowInFront, CommandMarch} {
		a := adventurerOn(image.Pt(12, 7))
		slow, fast := testEntity, testEntity
		slow.Speed, fast.Speed = 0.5, 2
		// The slowest is neither first nor last, so that the order doesn't matter.
		units := []*Unit{
			NewUnit(fast, image.Pt(9, 7)),
			NewUnit(slow, image.Pt(9, 8)),
			NewUnit(fast, image.Pt(9, 6)),
		}
		loner := NewUnit(fast, image.Pt(2, 7))
		a.Recruit(units)
		a.Command(command)
		for range 10 {
			before := make([][2]float64, len(units))
			for i, u := range units {
				before[i] = [2]float64{u.x, u.y}
			}
			a.LeadArmies(r, r)
			for i, u := range units {
				moved := math.Abs(u.x-before[i][0]) + math.Abs(u.y-before[i][1])
				if moved != slow.Speed {
					t.Fatalf("%v: unit %d moved %v, want %v", command, i, moved, slow.Speed)
				}
			}
		}

		// A unit outside the army keeps its own speed.
		x := loner.x
		loner.Update(r)
		if loner.x-x != fast.Speed {
			t.Errorf("%v: unrecruited unit moved %v, want %v", command, loner.x-x, fast.Speed)
		}
	}
}

func TestArmy_CombinedWeight(t *testing.T) {
	a := adventurerOn(image.Pt(5, 5))
	a.Weight = 100
	if got := new(Army).weight(); got != 0 {
		t.Errorf("empty army weighs %v, want 0", got)
	}
	light, heavy := testEntity, testEntity
	light.Weight, heavy.Weight = 0.75, 2.75
	a.Recruit([]*Unit{
		NewUnit(light, image.Pt(5, 6)),
		NewUnit(heavy, image.Pt(5, 7)),
		NewUnit(heavy, image.Pt(14, 14)), // out of reach
	})
	if got := a.attached().weight(); got != 3.5 {
		t.Errorf("army weighs %v, want 3.5", got)
	}
}

func TestArmy_CrossesGrassOnlyToFollow(t *testing.T) {
	// The path is one column, with grass on both sides and a wall in the grass.
	end := image.Pt(5, 0)
	level := testLevel([]image.Point{end})
	for i := range tilesPerLayer {
		if tileAt(i).X != 5 {
			level.Layers[0][i] = testGrass
		}
	}
	for _, p := range column(7, 5, 9) {
		level.Layers[0][tileIndex(p)] = testWall
	}
	if err := level.init(testTiles); err != nil {
		t.Fatal(err)
	}
	route, ground := NewRoute(level), NewGround(level)
	a := adventurerOn(image.Pt(5, 7))
	units := []*Unit{NewUnit(testEntity, image.Pt(5, 6)), NewUnit(testEntity, image.Pt(5, 8))}
	a.Recruit(units)
	run := func(ticks int) {
		t.Helper()
		for range ticks {
			a.LeadArmies(route, ground)
			for _, u := range units {
				if ground.Blocked(u.tile()) {
					t.Fatalf("unit walked into the wall at %v", u.tile())
				}
			}
		}
	}

	// The adventurer is across the wall, so the units have to go around it.
	a.x, a.y = unitPosition(image.Pt(10, 7))
	run(20 * ticksPerTile)
	checkStandingOn(t, units[0], image.Pt(9, 7))
	checkStandingOn(t, units[1], image.Pt(8, 7))

	// Marching brings them back to the path, and they stay on it.
	a.Command(CommandMarch)
	joined := make([]bool, len(units))
	for range 30 * ticksPerTile {
		run(1)
		for i, u := range units {
			onPath := !route.Blocked(u.tile())
			if joined[i] && !onPath {
				t.Fatalf("unit left the path again at %v", u.tile())
			}
			joined[i] = joined[i] || onPath
		}
	}
	for _, u := range units {
		checkStandingOn(t, u, end)
	}
}

func TestArmy_StopsOnTheNextTileAndCarriesOn(t *testing.T) {
	end := image.Pt(8, 0)
	r := NewRoute(testLevel([]image.Point{end}))
	a := adventurerOn(image.Pt(1, 0))
	u := NewUnit(testEntity, image.Pt(0, 0))
	a.Recruit([]*Unit{u})
	a.Command(CommandMarch)
	lead(a, r, ticksPerTile/2)

	a.Command(CommandStop)
	lead(a, r, 2*ticksPerTile)
	checkStandingOn(t, u, image.Pt(1, 0))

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
