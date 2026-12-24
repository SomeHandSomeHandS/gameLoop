package game

import (
	"fmt"
	"image"
	"math/rand/v2"
	"testing"
)

func sized(size Size) Entity {
	e := testEntity
	e.Size = size
	return e
}

func unitsOn(tile image.Point, sizes ...Size) []*Unit {
	units := make([]*Unit, len(sizes))
	for i, size := range sizes {
		units[i] = NewUnit(sized(size), tile)
	}
	return units
}

// farAway is where tests put an adventurer that they don't need.
var farAway = image.Pt(14, 14)

func TestCrowd_WhoFitsTogether(t *testing.T) {
	const vs, s, m, l, vl = SizeVerySmall, SizeSmall, SizeMedium, SizeLarge, SizeVeryLarge
	tile := image.Pt(5, 5)
	tests := []struct {
		there []Size
		size  Size
		want  bool
	}{
		{nil, vl, true},
		{[]Size{m, m}, m, true},
		{[]Size{m, m, m}, m, false},
		{[]Size{m, m, m}, vs, false},
		{[]Size{l}, m, true},
		{[]Size{l, m}, vs, true},
		{[]Size{l, m}, s, false},
		{[]Size{l}, l, true},
		{[]Size{l, l}, vs, false},
		// Very large leaves too little room for anyone else.
		{[]Size{vl}, vs, false},
		{[]Size{vs}, vl, false},
		{[]Size{s, s, s}, s, true},
		{[]Size{vs, vs, vs, vs, vs}, vs, true},
		{[]Size{vs, vs, vs, vs, vs, vs}, vs, false},
	}
	for _, tt := range tests {
		u := NewUnit(sized(tt.size), image.Pt(4, 5))
		NewCrowd(testLevel(nil).board, adventurerOn(farAway), append(unitsOn(tile, tt.there...), u))
		if got := u.fits(tile); got != tt.want {
			t.Errorf("%v joining %v: got %v, want %v", tt.size, tt.there, got, tt.want)
		}
	}
}

func TestCrowd_TileWithItsOwnCapacity(t *testing.T) {
	tile := image.Pt(5, 5)
	level := testLevel(nil)
	level.board.tiles[tileIndex(tile)].Capacity = 1
	u := NewUnit(sized(SizeMedium), image.Pt(4, 5))
	there := NewUnit(sized(SizeMedium), farAway)
	NewCrowd(level.board, adventurerOn(farAway), []*Unit{u, there})
	if !u.fits(tile) {
		t.Fatal("one medium unit doesn't fit")
	}
	there.from, there.to = tile, tile
	if u.fits(tile) {
		t.Fatal("two medium units fit")
	}
}

func TestUnit_FullEnd(t *testing.T) {
	near, far := image.Pt(5, 0), image.Pt(5, 9)
	run := func(ends ...image.Point) *Unit {
		r := NewRoute(testLevel(ends))
		u := NewUnit(testEntity, image.Pt(0, 0))
		units := append(unitsOn(near, SizeMedium, SizeMedium, SizeMedium), u)
		NewCrowd(testLevel(nil).board, adventurerOn(farAway), units)
		updateTimes(t, u, r, 30*ticksPerTile)
		return u
	}

	checkStandingOn(t, run(near, far), far)
	// With nowhere else to go, it waits as close as it can.
	checkStandingOn(t, run(near), near.Sub(image.Pt(1, 0)))
}

func TestUnit_WaitsForRoomAndCarriesOn(t *testing.T) {
	// A corridor along the top, so there is no way around.
	var walls []image.Point
	for x := range mapWidth {
		walls = append(walls, image.Pt(x, 1))
	}
	end := image.Pt(9, 0)
	r := NewRoute(testLevel([]image.Point{end}, walls...))
	u := NewUnit(testEntity, image.Pt(0, 0))
	there := unitsOn(image.Pt(4, 0), SizeLarge, SizeMedium, SizeVerySmall)
	NewCrowd(testLevel(nil).board, adventurerOn(farAway), append(there, u))

	updateTimes(t, u, r, 10*ticksPerTile)
	checkStandingOn(t, u, image.Pt(3, 0))
	for range 10 * ticksPerTile {
		there[1].Update(r)
		u.Update(r)
	}
	checkStandingOn(t, u, end)
}

func TestWalk_StopsAtFullTile(t *testing.T) {
	a := adventurerOn(image.Pt(5, 5))
	there := unitsOn(image.Pt(6, 5), SizeMedium, SizeMedium, SizeMedium)
	NewCrowd(testLevel(nil).board, a, there)
	walk := func(dir Dir) image.Point {
		for range ticksPerTile {
			a.Walk(dir, true)
		}
		return a.tile()
	}

	if got := walk(DirRight); got != image.Pt(5, 5) || a.moving {
		t.Fatalf("on %v moving=%v, want standing in front of the full tile", got, a.moving)
	}
	if got := walk(DirUp); got != image.Pt(5, 4) || !a.moving {
		t.Fatalf("on %v moving=%v, want walking away", got, a.moving)
	}
	walk(DirDown)
	there[0].from, there[0].to = farAway, farAway
	if got := walk(DirRight); got != image.Pt(6, 5) {
		t.Fatalf("on %v, want on the tile that now has room", got)
	}
}

func TestWalk_OwnArmyMakesWay(t *testing.T) {
	r := NewRoute(testLevel(nil))
	for _, command := range []Command{CommandFollowBehind, CommandFollowInFront} {
		for dir := range dirSteps {
			// Nobody fits on a tile with anyone else, and the adventurer is
			// surrounded.
			a := NewAdventurer(sized(SizeVeryLarge), 0, 0)
			middle := image.Pt(7, 7)
			a.x, a.y = unitPosition(middle)
			var units []*Unit
			for _, step := range dirSteps {
				units = append(units, unitsOn(middle.Add(step), SizeVeryLarge)...)
			}
			NewCrowd(testLevel(nil).board, a, units)
			a.Recruit(units)
			a.Command(command)
			for range 20 * ticksPerTile {
				a.Walk(dir, true)
				a.LeadArmy(r, r)
			}
			moved := a.tile().Sub(middle)
			if steps := max(moved.X, -moved.X) + max(moved.Y, -moved.Y); steps < 4 {
				t.Errorf("%v, walking %v: adventurer only got %d tiles away", command, dir, steps)
			}
		}
	}
}

// checkCapacity fails if anyone's tile is too full, going by where they are drawn.
func checkCapacity(t *testing.T, c *Crowd) {
	t.Helper()
	used := map[image.Point]float64{}
	for _, m := range c.members {
		e := m.entity()
		used[e.tile()] += e.Size.space()
	}
	for p, space := range used {
		if capacity := c.board.tiles[tileIndex(p)].Capacity; space > capacity {
			t.Fatalf("%v holds %v, more than its capacity of %v", p, space, capacity)
		}
	}
}

// TestCrowd_NeverOverCapacity plays the shipped maps at random with many units of
// all sizes, then lets them march and checks that they all settle down.
func TestCrowd_NeverOverCapacity(t *testing.T) {
	for seed := range uint64(6) {
		t.Run(fmt.Sprintf("seed %d", seed), func(t *testing.T) {
			t.Parallel()
			playAtRandom(t, seed)
		})
	}
}

func playAtRandom(t *testing.T, seed uint64) {
	t.Helper()
	rng := rand.New(rand.NewPCG(seed, 0))
	levels, err := InitLevels(shippedLevelsDir)
	if err != nil {
		t.Fatal(err)
	}
	for range seed % 3 {
		levels.setLevel()
	}
	level := levels.current
	route, ground := NewRoute(level), NewGround(level)

	// The units start on different path tiles, so nothing is too full.
	var units []*Unit
	for _, i := range rng.Perm(tilesPerLayer) {
		if p := tileAt(i); !route.Blocked(p) && len(units) < 20 {
			e := sized(Size(1 + rng.IntN(len(sizes))))
			e.Speed = 1 + rng.Float64()
			units = append(units, NewUnit(e, p))
		}
	}
	a := NewAdventurer(sized(Size(1+rng.IntN(len(sizes)))), 0, 0)
	a.Speed = 1.5
	crowd := NewCrowd(level.board, a, units)

	tick := func(dir Dir, walking bool) {
		a.Walk(dir, walking)
		a.LeadArmy(route, ground)
		for _, u := range units {
			if u.leader == nil {
				u.Update(route)
			}
		}
		checkCapacity(t, crowd)
	}
	var dir Dir
	for i := range 1500 {
		if i%20 == 0 {
			dir = Dir(rng.IntN(4))
		}
		if i%100 == 0 {
			a.Recruit(units)
			a.Command(Command(rng.IntN(4)))
		}
		if i%150 == 0 {
			p := tileAt(rng.IntN(tilesPerLayer))
			if level.board.SpritePath(p) {
				route.SetBlocked(p, !route.Blocked(p))
				ground.SetBlocked(p, route.Blocked(p))
			}
		}
		tick(dir, true)
	}

	route, ground = NewRoute(level), NewGround(level)
	a.Command(CommandMarch)
	for range 3000 {
		tick(0, false)
	}
	for range 100 {
		tick(0, false)
		for i, u := range units {
			if u.moving {
				t.Fatalf("unit %d is still walking around at %v", i, u.tile())
			}
		}
	}
	// The ends are as full as they can be: nobody next to one fits on it.
	for _, end := range level.Ends {
		for i, u := range units {
			if route.To(end).stepsFrom(u.tile()) == 1 && u.fits(end) {
				t.Errorf("unit %d waits next to %v, which has room", i, end)
			}
		}
	}
}

func TestNewGame_LimitsTiles(t *testing.T) {
	t.Chdir("..")
	g, err := NewGame()
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if g.player.crowd == nil || len(g.player.crowd.members) != 1+len(g.units)+len(g.enemies) {
			t.Fatal("not everyone is in the crowd")
		}
		g.levels.setLevel()
		g.startLevel()
	}
}
