package game

import (
	"encoding/json"
	"errors"
	"image"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Tests run from the game directory, so the shipped maps are one level up.
var shippedLevelsDir = filepath.Join("..", levelsDir)

func writeLevel(t *testing.T, dir, file string, level Level) {
	t.Helper()
	data, err := json.Marshal(level)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, file), data, 0o644); err != nil {
		t.Fatalf("failed to write level file: %v", err)
	}
}

// shippedTiles loads the tile properties that the shipped maps use.
func shippedTiles(t *testing.T) TileSet {
	t.Helper()
	set, err := loadTileSet(filepath.Join(shippedLevelsDir, tilesFile))
	if err != nil {
		t.Fatal(err)
	}
	return set
}

func filledLayer(size, tile int) []int {
	layer := make([]int, size)
	for i := range layer {
		layer[i] = tile
	}
	return layer
}

func TestInitLevels_ShippedMaps(t *testing.T) {
	levels, err := InitLevels(shippedLevelsDir)
	if err != nil {
		t.Fatalf("InitLevels returned error: %v", err)
	}

	// A tile where the cool and sweet maps differ, so swapped files are caught.
	const x, y = 2, 7
	pos := y*defaultMapSize + x

	check := func(name string, tile int) {
		t.Helper()
		if levels.current.Name != name {
			t.Fatalf("expected level %q, got %q", name, levels.current.Name)
		}
		if len(levels.current.Layers) != 2 {
			t.Fatalf("expected 2 layers, got %d", len(levels.current.Layers))
		}
		if got := levels.current.Layers[0][pos]; got != tile {
			t.Fatalf("expected tile %d at (%d,%d), got %d", tile, x, y, got)
		}
	}

	if levels.current.Name != "split layer" {
		t.Fatalf("the first level is %q", levels.current.Name)
	}
	levels.setLevel()
	check("simple layer", 243)
	levels.setLevel()
	check("cool layer", 244)
	levels.setLevel()
	check("sweet layer", 243)
	levels.setLevel()
	check("house layer", 243)
	// Pressing again stays on the last map.
	levels.setLevel()
	check("house layer", 243)
}

func TestHouseLevel_EveryStartLeadsToTheDoor(t *testing.T) {
	level, err := loadLevel(filepath.Join(shippedLevelsDir, "house.json"), shippedTiles(t))
	if err != nil {
		t.Fatal(err)
	}

	bottom := defaultMapSize - 1
	starts := []image.Point{{X: 0, Y: bottom}, {X: 7, Y: bottom}, {X: 14, Y: bottom}}
	if !slices.Equal(level.Starts, starts) {
		t.Fatalf("got starts %v, want %v", level.Starts, starts)
	}
	if len(level.Ends) != 1 {
		t.Fatalf("got %d end points, want 1", len(level.Ends))
	}
	door := level.Ends[0]
	if above, _ := level.board.Tile(door.Add(dirSteps[DirUp])); above.Name != "house" {
		t.Fatalf("tile above the end point is %q, want house", above.Name)
	}

	route := NewRoute(level)
	for _, w := range NewUnits(testEntity, level.Starts) {
		updateTimes(t, w, route, tilesPerLayer*ticksPerTile)
		checkStandingOn(t, w, door)
	}
}

func TestSimpleLevel_OnePathToTheGuardedDoor(t *testing.T) {
	g := newGameOn(t, "simple layer")
	level := g.levels.current

	door := image.Pt(7, 5)
	if want := []image.Point{{X: 7, Y: defaultMapSize - 1}}; !slices.Equal(level.Starts, want) {
		t.Errorf("got starts %v, want %v", level.Starts, want)
	}
	if want := []image.Point{door}; !slices.Equal(level.Ends, want) {
		t.Errorf("got ends %v, want %v", level.Ends, want)
	}
	if above, _ := level.board.Tile(door.Add(dirSteps[DirUp])); above.Name != "house" {
		t.Errorf("tile above the end point is %q, want house", above.Name)
	}

	// The path is one tile wide, also at the door.
	for y := door.Y; y < defaultMapSize; y++ {
		for x := range defaultMapSize {
			if got, want := level.board.SpritePath(image.Pt(x, y)), x == door.X; got != want {
				t.Errorf("sprite path at (%d,%d) is %v, want %v", x, y, got, want)
			}
		}
	}

	if !g.boss.holds(door) {
		t.Errorf("boss doesn't hold the end point %v", door)
	}
	armies := enemyArmies(g.enemies)
	if len(armies) != 2 || len(armies[1]) != 3 {
		t.Fatalf("got %d enemy armies, want the boss and an army of 3", len(armies))
	}
	for _, r := range armies[1] {
		if r.entity().Size != SizeMedium || !g.boss.touches(r.standsOn()) || r.standsOn().Y <= g.boss.on.Y {
			t.Errorf("guard %d isn't medium and in front of the boss", r.position)
		}
	}
	if len(g.units) != 1 {
		t.Errorf("got %d units, want 1", len(g.units))
	}
}

func TestSplitLevel_TwoWaysToTheHouse(t *testing.T) {
	g := newGameOn(t, "split layer")
	level := g.levels.current
	if level.Width < 2*defaultMapSize || level.Height < 3*defaultMapSize {
		t.Errorf("map is %d by %d, want at least twice as wide and three times as high as the others", level.Width, level.Height)
	}
	start, fork, join, door := level.Starts[0], image.Pt(14, 35), image.Pt(14, 12), level.Ends[0]
	if above, _ := level.board.Tile(door.Add(dirSteps[DirUp])); above.Name != "house" {
		t.Errorf("tile above the end point is %q, want house", above.Name)
	}
	if g.player.tile() != *level.Hero {
		t.Errorf("adventurer starts on %v, want %v", g.player.tile(), *level.Hero)
	}

	// Without one of the sides the other still leads to the door, and it is as long.
	left, right := image.Pt(5, 20), image.Pt(23, 20)
	route := NewRoute(level)
	steps := route.stepsFrom(start)
	for _, side := range []image.Point{left, right} {
		route.SetBlocked(side, true)
		if got := route.stepsFrom(start); got != steps {
			t.Errorf("without %v the door is %d steps away, want %d", side, got, steps)
		}
		route.SetBlocked(side, false)
	}
	// There is no other way, and only a single path before the fork and after the join.
	for _, tiles := range [][]image.Point{{left, right}, {fork}, {join}, {join.Add(dirSteps[DirUp])}} {
		for _, p := range tiles {
			route.SetBlocked(p, true)
		}
		if route.stepsFrom(start) != unreachable {
			t.Errorf("there is a way around %v", tiles)
		}
		for _, p := range tiles {
			route.SetBlocked(p, false)
		}
	}
	if got := join.Y - door.Y + 1; got != 8 {
		t.Errorf("%d tiles of single path before the house, want 8", got)
	}
}

func TestSplitLevel_ArmiesTakeEitherSide(t *testing.T) {
	for name, tt := range map[string]struct {
		via  image.Point
		side int
	}{
		"marching":       {image.Point{}, 23},
		"sent left":      {image.Pt(5, 20), 5},
		"sent right too": {image.Pt(23, 20), 23},
	} {
		t.Run(name, func(t *testing.T) {
			g := newGameOn(t, "split layer")
			// Only those at the door are left, so that both sides are open.
			for _, e := range g.enemies {
				if e != g.boss && !g.boss.touches(e.on) {
					e.hurt = e.Health
				}
			}
			clearFallen(g)
			u := g.units[0]
			giveArmy(g.player, CommandMarch, u)
			if tt.via != (image.Point{}) {
				g.player.Move(tt.via)
			}
			passed := map[int]bool{}
			for range 20 * 862 {
				if u.to.Y == 20 {
					passed[u.to.X] = true
				}
				if tt.via == u.to {
					g.player.Command(CommandMarch)
				}
				if g.enemies[0].touches(u.to) {
					break
				}
				g.playTick(Orders{})
			}
			if !g.enemies[0].touches(u.to) {
				t.Errorf("only got to %v, not to the guards", u.to)
			}
			if len(passed) != 1 || !passed[tt.side] {
				t.Errorf("passed columns %v, want %d", passed, tt.side)
			}
			t.Logf("got there in turn %d", g.phases.number())
		})
	}
}

func TestSplitLevel_GroupsAtTheCorners(t *testing.T) {
	g := newGameOn(t, "split layer")
	armies := enemyArmies(g.enemies)
	if len(armies) != 6 {
		t.Fatalf("got %d enemy armies, want 3 bosses and 3 armies of guards", len(armies))
	}
	// Each boss has his guards on the tile that units come from.
	for i, want := range []struct{ boss, guards image.Point }{
		{image.Pt(14, 5), image.Pt(14, 6)},
		{image.Pt(5, 12), image.Pt(5, 13)},
		{image.Pt(23, 35), image.Pt(22, 35)},
	} {
		boss := armies[i][0].occupant.(*Enemy)
		if !boss.boss || boss.Name != levelBoss || boss.on != want.boss {
			t.Errorf("got %s on %v, want a boss on %v", boss.Name, boss.on, want.boss)
		}
		guards := armies[3+i]
		if len(guards) != 3 || guards[0].standsOn() != want.guards {
			t.Errorf("got %d guards on %v, want 3 on %v", len(guards), guards[0].standsOn(), want.guards)
		}
	}
	if g.boss.on != g.levels.current.Ends[0] {
		t.Errorf("the boss that counts for the waves is on %v, not at the door", g.boss.on)
	}
}

func TestSplitLevel_GroupsStopBothSides(t *testing.T) {
	for name, tt := range map[string]struct {
		recruited bool
		via       image.Point
		guards    image.Point
	}{
		"marching":    {true, image.Point{}, image.Pt(5, 13)},
		"sent right":  {true, image.Pt(21, 35), image.Pt(22, 35)},
		"unrecruited": {false, image.Point{}, image.Pt(22, 35)},
	} {
		t.Run(name, func(t *testing.T) {
			g := newGameOn(t, "split layer")
			u := g.units[0]
			if tt.recruited {
				giveArmy(g.player, CommandMarch, u)
			}
			if tt.via != (image.Point{}) {
				g.player.Move(tt.via)
			}
			for range 10 * 862 {
				if adjacent(u.to, tt.guards) {
					break
				}
				g.playTick(Orders{})
			}
			if !adjacent(u.to, tt.guards) {
				t.Errorf("got to %v, not to the guards on %v", u.to, tt.guards)
			}
		})
	}
}

func TestNextLevel_SmallerMap(t *testing.T) {
	g := newGameOn(t, "split layer")
	large := g.screenSize()
	g.nextLevel()
	if size := g.screenSize(); size.X >= large.X || size.Y >= large.Y {
		t.Errorf("screen is %v, want it smaller than %v", size, large)
	}
	board := g.levels.current.board
	if !board.contains(g.player.tile()) {
		t.Errorf("adventurer is off the map on %v", g.player.tile())
	}
	for range 600 {
		g.player.Walk(DirRight, true)
	}
	if !board.contains(g.player.tile()) {
		t.Errorf("adventurer walked off the map to %v", g.player.tile())
	}
}

func TestWindowSize(t *testing.T) {
	screen := image.Pt(720, 735)
	for name, tt := range map[string]struct{ monitor, want image.Point }{
		"fits twice":      {image.Pt(3840, 2160), image.Pt(1440, 1470)},
		"just fits twice": {image.Pt(1920, 1570), image.Pt(1440, 1470)},
		"low":             {image.Pt(1920, 835), image.Pt(720, 735)},
		"narrow":          {image.Pt(1080, 1920), image.Pt(1080, 1102)},
		"unknown":         {image.Point{}, image.Pt(1440, 1470)},
	} {
		if got := windowSize(screen, tt.monitor); got != tt.want {
			t.Errorf("%s: got %v, want %v", name, got, tt.want)
		}
	}
}

func TestLoadLevel_InvalidSize(t *testing.T) {
	for _, size := range []image.Point{{X: mapWidth + 1, Y: 15}, {X: 15, Y: mapHeight + 1}, {X: -1, Y: -1}} {
		level := Level{Width: size.X, Height: size.Y, Layers: [][]int{filledLayer(size.X*size.Y, testFloor)}}
		if err := level.init(testTiles); err == nil {
			t.Errorf("a map of %v was loaded", size)
		}
	}
}

func TestInitLevels_MissingFile(t *testing.T) {
	files := append([]string{tilesFile}, levelFiles...)
	for _, missing := range files {
		dir := t.TempDir()
		for _, file := range files {
			if file == missing {
				continue
			}
			data, err := os.ReadFile(filepath.Join(shippedLevelsDir, file))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, file), data, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := InitLevels(dir); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("without %s: got error %v, want a missing file", missing, err)
		}
	}
}

func TestLoadLevel_InvalidJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(path, []byte("{invalid json}"), 0o644); err != nil {
		t.Fatalf("failed to write level file: %v", err)
	}
	if _, err := loadLevel(path, testTiles); err == nil {
		t.Fatal("expected an error for invalid JSON, got nil")
	}
}

func TestLoadLevel_InvalidLayers(t *testing.T) {
	const size = defaultMapSize * defaultMapSize
	tests := map[string][][]int{
		"no layers":     nil,
		"short layer":   {filledLayer(size-1, 1)},
		"long layer":    {filledLayer(size, 1), filledLayer(size+1, 1)},
		"negative tile": {filledLayer(size, -1)},
		"unknown tile":  {filledLayer(size, 3)},
	}

	for name, layers := range tests {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeLevel(t, dir, "level.json", Level{Name: name, Layers: layers})
			if _, err := loadLevel(filepath.Join(dir, "level.json"), testTiles); err == nil {
				t.Fatal("expected an error, got nil")
			}
		})
	}
}
