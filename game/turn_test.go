package game

import (
	"fmt"
	"image"
	"testing"
)

// newTestGame returns a game on the first shipped map, at its first tick.
func newTestGame(t *testing.T) *Game {
	t.Helper()
	t.Chdir("..")
	g, err := NewGame()
	if err != nil {
		t.Fatal(err)
	}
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
		u.leader, g.player.army = nil, Army{}
		playUntil(t, g, p)
		g.player.x, g.player.y = u.x, u.y
		g.playTick(Orders{recruit: true, command: CommandStop, commanding: true})
		if got, want := u.leader != nil, p == PhaseStandby; got != want {
			t.Errorf("%v: recruited is %v, want %v", p, got, want)
		}
		if got, want := g.player.army.command == CommandStop, p == PhaseStandby; got != want {
			t.Errorf("%v: commanded is %v, want %v", p, got, want)
		}
	}
}

func TestTurn_MovesOnlyInMain(t *testing.T) {
	g := newTestGame(t)
	u := g.units[0]
	for range 2 {
		for p := PhaseStart; p <= PhaseEnd; p++ {
			playUntil(t, g, p)
			px, ux, uy := g.player.x, u.x, u.y
			for range phases[p].ticks {
				if g.phases.current != p {
					t.Fatalf("left the %v phase early", p)
				}
				g.playTick(Orders{dir: DirRight, walking: true})
			}
			if got, want := g.player.x != px, p == PhaseMain; got != want {
				t.Errorf("%v: adventurer moved is %v, want %v", p, got, want)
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
	g.crowd = NewCrowd(g.levels.current.board, g.player, g.units)
	g.route.SetEnds([]image.Point{{X: 14, Y: 12}})
	g.player.x, g.player.y = unitPosition(image.Pt(2, 9))
	g.player.Speed = 1.5
	for _, u := range []*Unit{slow, fast} {
		u.leader = g.player
		g.player.army.units = append(g.player.army.units, u)
	}
	g.player.Command(CommandMarch)

	for turn := 1; turn <= 2; turn++ {
		playUntil(t, g, PhaseMain)
		x := g.player.x
		for range phases[PhaseMain].ticks {
			g.playTick(Orders{dir: DirRight, walking: true})
		}
		if got := g.player.x - x; got != 3*tileSize {
			t.Errorf("turn %d: adventurer moved %v pixels, want 3 tiles", turn, got)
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

func TestTurn_ArmyCatchesUpBeforeFights(t *testing.T) {
	g := newTestGame(t)
	// late is how many ticks into the main phase the adventurer sets off.
	for _, late := range []int{0, 60, phases[PhaseMain].ticks - 20} {
		for _, command := range []Command{CommandFollowBehind, CommandFollowInFront} {
			t.Run(fmt.Sprintf("%v after %d ticks", command, late), func(t *testing.T) {
				g.startLevel()
				g.enemies = nil
				g.units = armyOn(1, image.Pt(3, 12), image.Pt(2, 12), image.Pt(1, 12))
				g.crowd = NewCrowd(g.levels.current.board, g.player, g.units)
				g.player.x, g.player.y = unitPosition(image.Pt(5, 12))
				for _, u := range g.units {
					u.leader = g.player
				}
				g.player.army = Army{units: g.units, command: command}

				// Turning around takes the army the furthest.
				for turn, dir := range []Dir{DirRight, DirLeft, DirRight} {
					playUntil(t, g, PhaseMain)
					for g.phases.current == PhaseMain {
						g.playTick(Orders{dir: dir, walking: phases[PhaseMain].ticks-g.phases.ticksLeft() >= late})
					}
					side := dirSteps[dir]
					if command == CommandFollowBehind {
						side = side.Mul(-1)
					}
					for i, u := range g.units {
						if want := g.player.tile().Add(side.Mul(i + 1)); u.from != want || u.to != want {
							t.Errorf("turn %d: unit %d is on %v, want %v", turn, i, u.to, want)
						}
					}
				}
			})
		}
	}
}

func TestTurn_WaitsForTheArmyOnlySoLong(t *testing.T) {
	g := newTestGame(t)
	playUntil(t, g, PhaseStandby)
	g.player.x, g.player.y = g.units[0].x, g.units[0].y
	g.playTick(Orders{recruit: true})
	playUntil(t, g, PhaseMain)
	x := 0.0
	for ticks := 0; g.phases.current == PhaseMain; ticks++ {
		if ticks > phases[PhaseMain].ticks+maxOvertime+2*ticksPerTile {
			t.Fatal("the main phase doesn't end")
		}
		if ticks == phases[PhaseMain].ticks {
			x = g.player.x
		}
		// Keep the unit from ever arriving.
		u := g.units[0]
		if g.overtime > 0 && g.overtime < maxOvertime {
			u.from, u.to = image.Pt(0, 12), image.Pt(0, 12)
			u.x, u.y = unitPosition(u.to)
		}
		g.playTick(Orders{dir: DirRight, walking: true})
	}
	if x != 0 && g.player.x != x {
		t.Error("the adventurer walked on while waiting for the army")
	}
}
