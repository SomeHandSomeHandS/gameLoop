package game

import (
	"image"
	"slices"
	"testing"
)

// newTestGame returns a game on the cool map, as newGameOn does.
func newTestGame(t *testing.T) *Game {
	t.Helper()
	return newGameOn(t, "cool layer")
}

// newGameOn returns a game on the shipped map with the given name, at its first tick.
// Everyone gets their best rolls, so that battles always go the same way.
func newGameOn(t *testing.T, name string) *Game {
	t.Helper()
	t.Chdir("..")
	g, err := NewGame()
	if err != nil {
		t.Fatal(err)
	}
	g.roll = highRoll
	for g.levels.current.Name != name {
		if len(g.levels.next) == 0 {
			t.Fatalf("no map is called %q", name)
		}
		g.levels.setLevel()
	}
	g.startLevel()
	return g
}

// playUntil plays without orders up to the first tick of phase p.
func playUntil(t *testing.T, g *Game, p Phase) {
	t.Helper()
	for range 10000 {
		if g.phases.current == p && g.phases.starting() {
			return
		}
		g.playTick(Orders{})
	}
	t.Fatalf("never got to the %v phase", p)
}

func TestTurn_RecruitsAndCommandsOnlyInStandby(t *testing.T) {
	g := newTestGame(t)
	u := g.units[0]
	for p := PhaseStart; p <= PhaseEnd; p++ {
		u.army = nil
		g.player.leaveArmies()
		playUntil(t, g, p)
		g.player.x, g.player.y = u.x, u.y
		g.playTick(Orders{recruit: true, command: CommandStop, commanding: true})
		if got, want := u.army != nil, p == PhaseStandby; got != want {
			t.Errorf("%v: recruited is %v, want %v", p, got, want)
		}
		if got, want := u.army != nil && u.army.command == CommandStop, p == PhaseStandby; got != want {
			t.Errorf("%v: commanded is %v, want %v", p, got, want)
		}
	}
}

func TestTurn_UnitsMoveOnlyInMain(t *testing.T) {
	g := newTestGame(t)
	u := g.units[0]
	for range 2 {
		for p := PhaseStart; p <= PhaseEnd; p++ {
			playUntil(t, g, p)
			px, ux, uy := g.player.x, u.x, u.y
			// Back and forth, to stay on the map.
			dir := []Dir{DirRight, DirLeft}[p%2]
			for range phases[p].ticks {
				if g.phases.current != p {
					t.Fatalf("left the %v phase early", p)
				}
				g.playTick(Orders{dir: dir, walking: true})
			}
			if g.player.x == px {
				t.Errorf("%v: adventurer didn't move", p)
			}
			if got, want := u.x != ux || u.y != uy, p == PhaseMain; got != want {
				t.Errorf("%v: unit moved is %v, want %v", p, got, want)
			}
		}
	}
}

func TestTilesPerTurn(t *testing.T) {
	for speed, want := range map[float64]float64{0.1: 1, 0.5: 1, 1: 2, 1.5: 3, 1.7: 3, 2: 4} {
		if got := tilesPerTurn(speed); got != want {
			t.Errorf("speed %v: got %v tiles, want %v", speed, got, want)
		}
	}
}

func TestTurn_TilesDependOnSpeed(t *testing.T) {
	g := newTestGame(t)
	// Three units walk along the bottom path; two are in the army, and the slow
	// one holds the other back.
	loner := NewUnit(testEntity, image.Pt(0, 12))
	slow, fast := NewUnit(testEntity, image.Pt(1, 12)), NewUnit(testEntity, image.Pt(2, 12))
	loner.Speed, slow.Speed, fast.Speed = 2, 1, 2
	g.units = []*Unit{loner, slow, fast}
	g.enemies = nil
	g.crowd = NewCrowd(g.levels.current.board, g.player, g.units)
	g.route.SetEnds([]image.Point{{X: 14, Y: 12}})
	g.player.x, g.player.y = unitPosition(image.Pt(2, 9))
	giveArmy(g.player, CommandMarch, slow, fast)

	for turn := 1; turn <= 2; turn++ {
		playUntil(t, g, PhaseMain)
		for range phases[PhaseMain].ticks {
			g.playTick(Orders{})
		}
		checkOn := func(u *Unit, x int) {
			t.Helper()
			if want, _ := unitPosition(image.Pt(x, 12)); u.x != want {
				t.Errorf("turn %d: unit at x=%v, want %v", turn, u.x, want)
			}
		}
		checkOn(loner, 4*turn)
		checkOn(slow, 1+2*turn)
		checkOn(fast, 2+2*turn)
	}
}

func TestTurn_UnitsEndMainOnWholeTile(t *testing.T) {
	g := newTestGame(t)
	playUntil(t, g, PhaseStandby)
	g.player.x, g.player.y = g.units[0].x, g.units[0].y
	g.playTick(Orders{recruit: true})
	for turn := range 6 {
		playUntil(t, g, PhaseMain)
		// The adventurer sets off later every turn, so that its army does too.
		for g.phases.current == PhaseMain {
			late := phases[PhaseMain].ticks - g.phases.ticksLeft() - turn*20
			g.playTick(Orders{dir: DirRight, walking: late >= 0})
		}
		for i, u := range g.units {
			if x, y := unitPosition(u.to); u.x != x || u.y != y {
				t.Errorf("turn %d: unit %d stopped between tiles", turn, i)
			}
		}
	}
}

func TestTurn_MainIsLongEnough(t *testing.T) {
	g := newTestGame(t)
	for _, kinds := range []map[string]Entity{g.entities.adventurers, g.entities.units} {
		for name, e := range kinds {
			if ticks := tilesPerTurn(e.Speed) * tileSize / e.Speed; ticks > float64(phases[PhaseMain].ticks) {
				t.Errorf("%s needs %v ticks to use up its tiles, but main has %d", name, ticks, phases[PhaseMain].ticks)
			}
		}
	}
}

func TestTurn_NewMapStartsOver(t *testing.T) {
	g := newTestGame(t)
	playUntil(t, g, PhaseMain)
	g.levels.setLevel()
	g.startLevel()
	if g.phases != (PhaseLoop{}) {
		t.Fatalf("new map starts in the %v phase", g.phases.current)
	}
}

// followGame returns a game on the first map with no enemies, with the adventurer on tile
// at and an army on the other tiles.
func followGame(t *testing.T, command Command, at image.Point, tiles ...image.Point) *Game {
	g := newTestGame(t)
	g.enemies = nil
	g.units = armyOn(1, tiles...)
	g.crowd = NewCrowd(g.levels.current.board, g.player, g.units)
	g.player.x, g.player.y = unitPosition(at)
	// The army keeps its own list, as the game does.
	giveArmy(g.player, command, slices.Clone(g.units)...)
	return g
}

func TestTurn_ArmyStaysWithinItsSpeed(t *testing.T) {
	// Following or marching, a unit with speed 1 moves at most 2 tiles in a turn.
	for command := CommandFollowBehind; command <= CommandMarch; command++ {
		t.Run(command.String(), func(t *testing.T) {
			g := followGame(t, command, image.Pt(9, 12), image.Pt(0, 12))
			u := g.units[0]
			for range 4 {
				playUntil(t, g, PhaseMain)
				from := u.to
				playUntil(t, g, PhaseCombat)
				moved := NewGround(g.levels.current).To(from).stepsFrom(u.to)
				if want := int(tilesPerTurn(u.Speed)); moved > want || command != CommandStop && moved != want {
					t.Errorf("moved %d tiles from %v to %v, want %d", moved, from, u.to, want)
				}
			}
		})
	}
}

func TestTurn_CatchesUpOverMoreTurns(t *testing.T) {
	g := followGame(t, CommandFollowBehind, image.Pt(9, 12), image.Pt(3, 12))
	u := g.units[0]
	for _, want := range []int{5, 7, 8, 8} {
		playUntil(t, g, PhaseMain)
		playUntil(t, g, PhaseCombat)
		if u.to != image.Pt(want, 12) {
			t.Fatalf("unit is on %v, want x=%d", u.to, want)
		}
	}
}

func TestTurn_ReturnsToPathIfItCantCatchUp(t *testing.T) {
	g := followGame(t, CommandFollowBehind, image.Pt(5, 11), image.Pt(5, 12))
	path := g.levels.current.board.SpritePath
	u := g.units[0]
	grass := image.Pt(-1, -1)
	// Find a place on the grass more than two tiles from the path, and one next to it.
	for i := range tilesPerLayer {
		p := tileAt(i)
		if steps := g.route.joining(g.ground).stepsFrom(p); steps >= 4 && g.levels.current.board.Traversable(p) {
			grass = p
		}
	}
	if !onMap(grass) {
		t.Skip("the map has no grass that far from the path")
	}
	g.player.x, g.player.y = unitPosition(grass)
	for turn := range 8 {
		playUntil(t, g, PhaseMain)
		playUntil(t, g, PhaseCombat)
		if !path(u.to) || u.from != u.to {
			t.Fatalf("turn %d: unit stopped on %v, off the path", turn, u.to)
		}
	}

	// On the grass itself, it goes back to the path as soon as it can.
	next := grass
	for !path(next) {
		dir, ok := g.route.joining(g.ground).Next(next, DirRight)
		if !ok {
			t.Fatal("no way back to the path")
		}
		next = next.Add(dirSteps[dir])
		if !path(next) {
			u.from, u.to = next, next
		}
	}
	u.x, u.y = unitPosition(u.to)
	g.player.x, g.player.y = unitPosition(image.Pt(0, 0))
	playUntil(t, g, PhaseMain)
	playUntil(t, g, PhaseCombat)
	if !path(u.to) {
		t.Errorf("unit stayed on the grass at %v", u.to)
	}
}

// spreadGame puts three enemies in a row, with the adventurer two tiles in front of the
// middle one and an army in line behind.
func spreadGame(t *testing.T, units int) *Game {
	var line []image.Point
	for i := range units {
		line = append(line, image.Pt(7, 11+i%3))
	}
	g := followGame(t, CommandFollowBehind, image.Pt(7, 10), line...)
	g.enemies = testEnemies(1000, image.Pt(6, 8), image.Pt(7, 8), image.Pt(8, 8))
	g.crowd.addEnemies(g.enemies)
	return g
}

func inFight(g *Game) []int {
	var positions []int
	for _, f := range g.battle.waiting {
		for _, m := range f.members {
			positions = append(positions, m.position)
		}
	}
	return positions
}

func TestTurn_ArmySpreadsOutToFight(t *testing.T) {
	g := spreadGame(t, 3)
	for _, u := range g.units {
		u.Speed = 2
	}
	playUntil(t, g, PhaseMain)
	for g.phases.current == PhaseMain {
		g.playTick(Orders{dir: DirUp, walking: g.player.tile().Y > 9})
	}
	if got := inFight(g); !slices.Equal(got, []int{1, 2, 3, 4}) {
		t.Fatalf("positions %v take part, want all four", got)
	}
	tiles := map[image.Point]bool{}
	for _, u := range g.units {
		tiles[u.to] = true
		if u.from != u.to {
			t.Error("a unit stopped between tiles")
		}
	}
	if len(tiles) < 2 {
		t.Errorf("the units all stand on %v, want them spread out", tiles)
	}

	// They line up again when the adventurer leaves.
	for range 2 {
		playUntil(t, g, PhaseMain)
		for g.phases.current == PhaseMain {
			g.playTick(Orders{dir: DirDown, walking: true})
		}
	}
	if g.battle == nil || len(g.battle.waiting) != 0 {
		t.Error("the army stayed with the enemy")
	}
}

func TestTurn_SpreadsOutOnlyInReach(t *testing.T) {
	g := spreadGame(t, 3)
	// With speed 1 they have 2 tiles, too few for the last one in line.
	playUntil(t, g, PhaseMain)
	for g.phases.current == PhaseMain {
		g.playTick(Orders{dir: DirUp, walking: g.player.tile().Y > 9})
	}
	if got := inFight(g); !slices.Equal(got, []int{1, 2}) && !slices.Equal(got, []int{1, 2, 3}) {
		t.Errorf("positions %v take part, want the last unit to sit out", got)
	}
	for range 3 {
		playUntil(t, g, PhaseMain)
		playUntil(t, g, PhaseCombat)
	}
	if got := inFight(g); !slices.Equal(got, []int{1, 2, 3, 4}) {
		t.Errorf("positions %v take part after more turns, want all four", got)
	}
}

func TestTurn_NoTimeToSpreadOut(t *testing.T) {
	g := spreadGame(t, 3)
	for _, u := range g.units {
		u.Speed = 2
	}
	playUntil(t, g, PhaseMain)
	for g.phases.current == PhaseMain {
		// The adventurer gets there just before the phase ends.
		g.playTick(Orders{dir: DirUp, walking: g.phases.ticksLeft() <= 12 && g.player.tile().Y > 9})
	}
	if got := inFight(g); !slices.Equal(got, []int{1}) {
		t.Errorf("positions %v take part, want only the adventurer", got)
	}
}

func TestTurn_SpreadsOutWithinTileCapacity(t *testing.T) {
	g := spreadGame(t, 9)
	for _, u := range g.units {
		u.Speed = 2
	}
	for range 4 {
		playUntil(t, g, PhaseMain)
		for g.phases.current == PhaseMain {
			g.playTick(Orders{dir: DirUp, walking: g.player.tile().Y > 9})
			checkCapacity(t, g.crowd)
		}
	}
	if got := inFight(g); len(got) != 10 {
		t.Errorf("positions %v take part, want all ten", got)
	}
}

func TestTurn_MarchingArmySpreadsOutAtTheEnd(t *testing.T) {
	g := spreadGame(t, 9)
	for _, u := range g.units {
		u.Speed = 2
	}
	g.player.Command(CommandMarch)
	g.player.x, g.player.y = unitPosition(image.Pt(0, 0))
	g.route.SetEnds([]image.Point{{X: 7, Y: 9}})
	for range 5 {
		playUntil(t, g, PhaseMain)
		playUntil(t, g, PhaseCombat)
	}
	if got := inFight(g); len(got) != 9 {
		t.Errorf("positions %v take part, want all nine units", got)
	}
}
