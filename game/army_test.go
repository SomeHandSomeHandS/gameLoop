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
		a.LeadArmies(r)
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

func TestRecruit_ArmyFitsOnOneTile(t *testing.T) {
	a := adventurerOn(image.Pt(5, 5))
	near, other := image.Pt(5, 5), image.Pt(6, 5)
	units := append(unitsOn(near, SizeMedium, SizeLarge, SizeMedium, SizeVerySmall, SizeLarge), unitsOn(other, SizeSmall)...)
	a.Recruit(units)
	// The second medium one doesn't fit any more, and starts an army that waits. The very small one
	// still fits in the first. The last one is on another tile than the second army.
	want := [][]*Unit{{units[0], units[1], units[3]}, {units[2], units[4]}, {units[5]}}
	if len(a.armies) != len(want) {
		t.Fatalf("got %d armies, want %d", len(a.armies), len(want))
	}
	for i, army := range a.armies {
		if !slices.Equal(army.units, want[i]) {
			t.Errorf("army %d has %d units, want %d", i, len(army.units), len(want[i]))
		}
		if army.attached() != (i == 0) {
			t.Errorf("army %d attached is %v", i, army.attached())
		}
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

func TestArmy_FollowsOnOneTile(t *testing.T) {
	r := NewRoute(testLevel(nil))
	for _, tt := range []struct {
		command Command
		heading Dir
		want    image.Point
	}{
		{CommandFollowBehind, DirRight, image.Point{X: 6, Y: 7}},
		{CommandFollowBehind, DirUp, image.Point{X: 7, Y: 8}},
		{CommandFollowInFront, DirRight, image.Point{X: 8, Y: 7}},
		{CommandFollowInFront, DirDown, image.Point{X: 7, Y: 8}},
	} {
		a := adventurerOn(image.Pt(7, 7))
		a.heading = tt.heading
		units := []*Unit{NewUnit(testEntity, image.Pt(7, 5)), NewUnit(testEntity, image.Pt(9, 7))}
		a.Recruit(units)
		a.Command(tt.command)
		lead(a, r, 10*ticksPerTile)
		for _, u := range units {
			checkStandingOn(t, u, tt.want)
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
		a.LeadArmies(r)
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
			a.LeadArmies(r)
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
			NewUnit(slow, image.Pt(9, 7)),
			NewUnit(fast, image.Pt(9, 7)),
		}
		loner := NewUnit(fast, image.Pt(2, 7))
		a.Recruit(units)
		a.Command(command)
		for range 10 {
			before := make([][2]float64, len(units))
			for i, u := range units {
				before[i] = [2]float64{u.x, u.y}
			}
			a.LeadArmies(r)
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
