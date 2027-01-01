package game

import (
	"image"
	"path/filepath"
	"testing"
)

const (
	testFloor = 1
	testGrass = 2
	testWall  = 9
)

var testTiles = TileSet{
	testFloor: {Name: "floor", SpritePath: true, Traversable: true, Capacity: defaultCapacity},
	testGrass: {Name: "grass", CanBecomeSpritePath: true, Traversable: true, Capacity: defaultCapacity},
	testWall:  {Name: "wall", Capacity: defaultCapacity},
}

// testLevel is an open map with walls on the given tiles.
func testLevel(ends []image.Point, walls ...image.Point) *Level {
	layer := filledLayer(tilesPerLayer, testFloor)
	for _, w := range walls {
		layer[tileIndex(w)] = testWall
	}
	layers := [][]int{layer}
	board, err := NewBoard(layers, image.Pt(mapWidth, mapHeight), testTiles)
	if err != nil {
		panic(err)
	}
	return &Level{Width: mapWidth, Height: mapHeight, Layers: layers, Ends: ends, board: board}
}

// column returns the tiles of column x from y0 to y1.
func column(x, y0, y1 int) []image.Point {
	var tiles []image.Point
	for y := y0; y <= y1; y++ {
		tiles = append(tiles, image.Pt(x, y))
	}
	return tiles
}

// follow walks the route tile by tile and returns where it stops and the number
// of steps taken.
func follow(t *testing.T, r *Route, p image.Point) (image.Point, int) {
	t.Helper()
	heading := DirRight
	for steps := 0; steps <= tilesPerLayer; steps++ {
		dir, ok := r.Next(p, heading)
		if !ok {
			return p, steps
		}
		heading = dir
		p = p.Add(dirSteps[dir])
		if r.Blocked(p) {
			t.Fatalf("route goes through blocked tile %v", p)
		}
	}
	t.Fatal("route never stops")
	return p, 0
}

func TestRoute_NearestEnd(t *testing.T) {
	ends := []image.Point{{X: 0, Y: 0}, {X: 14, Y: 14}}
	r := NewRoute(testLevel(ends))

	for _, tt := range []struct {
		start, end image.Point
		steps      int
	}{
		{image.Pt(3, 2), ends[0], 5},
		{image.Pt(10, 12), ends[1], 6},
		{ends[0], ends[0], 0},
	} {
		if end, steps := follow(t, r, tt.start); end != tt.end || steps != tt.steps {
			t.Errorf("from %v: got %v in %d steps, want %v in %d", tt.start, end, steps, tt.end, tt.steps)
		}
	}
}

func TestRoute_AroundWalls(t *testing.T) {
	// The wall leaves one gap, at the bottom of the map.
	end := image.Pt(10, 0)
	r := NewRoute(testLevel([]image.Point{end}, column(5, 0, mapHeight-2)...))

	if got, steps := follow(t, r, image.Pt(0, 0)); got != end || steps != 10+2*(mapHeight-1) {
		t.Fatalf("got %v in %d steps", got, steps)
	}
}

func TestRoute_KeepsToSpritePath(t *testing.T) {
	// Grass is traversable, but the only way through it is one floor tile.
	level := testLevel([]image.Point{{X: 10, Y: 0}})
	for _, p := range column(5, 0, mapHeight-2) {
		level.Layers[0][tileIndex(p)] = testGrass
	}
	if err := level.init(testTiles); err != nil {
		t.Fatal(err)
	}

	r := NewRoute(level)
	if got, steps := follow(t, r, image.Pt(0, 0)); got != level.Ends[0] || steps != 10+2*(mapHeight-1) {
		t.Fatalf("got %v in %d steps", got, steps)
	}
}

func TestToggleBlocked_OnlySpritePath(t *testing.T) {
	path, grass := image.Pt(7, 10), image.Pt(0, 0)
	levels, err := InitLevels(shippedLevelsDir)
	if err != nil {
		t.Fatal(err)
	}
	// The simple map.
	levels.setLevel()
	g := &Game{levels: levels, route: NewRoute(levels.current)}

	g.toggleBlocked(path)
	if !g.route.Blocked(path) {
		t.Error("path tile was not blocked")
	}
	g.toggleBlocked(path)
	if g.route.Blocked(path) {
		t.Error("path tile was not opened again")
	}
	g.toggleBlocked(grass)
	if !g.route.Blocked(grass) {
		t.Error("grass was opened to units")
	}
}

func TestRoute_ChangesDuringLevel(t *testing.T) {
	start, end := image.Pt(0, 0), image.Pt(10, 0)
	gap := image.Pt(5, mapHeight-1)
	r := NewRoute(testLevel([]image.Point{end}, column(5, 0, mapHeight-2)...))

	r.SetBlocked(gap, true)
	if _, ok := r.Next(start, DirRight); ok {
		t.Fatal("found a way through a closed wall")
	}

	r.SetEnds([]image.Point{end, {X: 0, Y: 4}})
	if got, _ := follow(t, r, start); got != image.Pt(0, 4) {
		t.Fatalf("got %v, want the new end point", got)
	}

	r.SetEnds([]image.Point{end})
	r.SetBlocked(gap, false)
	if got, _ := follow(t, r, start); got != end {
		t.Fatalf("got %v after reopening, want %v", got, end)
	}

	// Off the map is ignored, not a crash.
	r.SetBlocked(image.Pt(-1, 0), true)
	r.SetEnds([]image.Point{{X: 99, Y: 99}})
	if _, ok := r.Next(start, DirRight); ok {
		t.Fatal("found a way to an end point off the map")
	}
}

func TestRoute_ShippedMaps(t *testing.T) {
	set := shippedTiles(t)
	for _, file := range levelFiles {
		level, err := loadLevel(filepath.Join(shippedLevelsDir, file), set)
		if err != nil {
			t.Fatal(err)
		}
		if len(level.Starts) < 1 || len(level.Ends) < 1 {
			t.Fatalf("%s: expected a start point and an end point", file)
		}
		r := NewRoute(level)
		used := map[image.Point]bool{}
		for _, start := range level.Starts {
			end, _ := follow(t, r, start)
			if r.stepsFrom(end) != 0 {
				t.Errorf("%s: no way from %v to an end point", file, start)
			}
			used[end] = true
		}
		if len(used) != len(level.Ends) {
			t.Errorf("%s: only %d of %d end points are used", file, len(used), len(level.Ends))
		}
	}
}

func TestLoadLevel_InvalidPoints(t *testing.T) {
	ok := []image.Point{{X: 1, Y: 1}}
	wall := image.Pt(3, 3)
	tests := map[string]struct{ starts, ends []image.Point }{
		"start off map":  {[]image.Point{{X: mapWidth, Y: 0}}, ok},
		"end off map":    {ok, []image.Point{{X: 0, Y: -1}}},
		"start on solid": {[]image.Point{wall}, ok},
		"end on solid":   {ok, []image.Point{wall}},
		"no ends":        {ok, nil},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			level := testLevel(tt.ends, wall)
			level.Starts = tt.starts
			writeLevel(t, dir, "level.json", *level)
			if _, err := loadLevel(filepath.Join(dir, "level.json"), testTiles); err == nil {
				t.Fatal("expected an error, got nil")
			}
		})
	}
}
