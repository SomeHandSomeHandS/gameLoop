package game

import (
	"image"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// playTurns plays whole turns without orders.
func playTurns(t *testing.T, g *Game, turns int) {
	t.Helper()
	for range turns {
		g.playTick(Orders{})
		playUntil(t, g, PhaseStart)
	}
}

func TestMove_ArmyGoesToTheTileAndStays(t *testing.T) {
	g := followGame(t, CommandFollowBehind, image.Pt(3, 8), image.Pt(2, 8), image.Pt(1, 9))
	army := g.player.active
	goal := image.Pt(9, 9)
	g.playTick(Orders{goal: goal, moving: true})
	if army.attached() || army.command != CommandMove {
		t.Fatalf("army has command %v, want a detached one that moves", army.command)
	}

	playTurns(t, g, 5)
	for _, u := range g.units {
		checkStandingOn(t, u, goal)
	}
	// It doesn't follow the adventurer from there.
	g.player.x, g.player.y = unitPosition(image.Pt(1, 12))
	playTurns(t, g, 2)
	for _, u := range g.units {
		checkStandingOn(t, u, goal)
	}
}

func TestMove_OnlyInMainAndWithinSpeed(t *testing.T) {
	g := followGame(t, CommandFollowBehind, image.Pt(1, 12), image.Pt(0, 12))
	u := g.units[0]
	g.playTick(Orders{goal: image.Pt(14, 12), moving: true})
	for range 3 {
		x := u.x
		playUntil(t, g, PhaseMain)
		if u.x != x {
			t.Fatal("moved outside the main phase")
		}
		from := u.to
		playUntil(t, g, PhaseCombat)
		if moved := tilesApart(from, u.to); moved != int(tilesPerTurn(u.Speed)) {
			t.Fatalf("moved %d tiles, want %v", moved, tilesPerTurn(u.Speed))
		}
	}
}

func TestMove_EveryTileIsReachedInTheEnd(t *testing.T) {
	start := image.Pt(0, 12)
	g := followGame(t, CommandFollowBehind, start, start)
	u := g.units[0]
	for i := range tilesPerLayer {
		goal := tileAt(i)
		u.Entity = u.Entity.placedAt(unitPosition(start))
		u.from, u.to = start, start
		if g.route.Blocked(goal) || g.route.To(goal).stepsFrom(start) == unreachable {
			continue
		}
		g.playTick(Orders{goal: goal, moving: true})
		// Skip the phases without any moves, and the rest of main once the unit stops, to save time.
		for range 40 {
			g.phases = PhaseLoop{current: PhaseMain}
			for g.phases.current == PhaseMain {
				g.playTick(Orders{})
				if !u.moving {
					break
				}
			}
			if u.to == goal {
				break
			}
		}
		if u.to != goal {
			t.Errorf("unit is stuck on %v on the way to %v", u.to, goal)
		}
	}
}

func TestMove_OverflowsToTilesNextToIt(t *testing.T) {
	g := followGame(t, CommandFollowBehind, image.Pt(7, 9),
		image.Pt(5, 9), image.Pt(5, 9), image.Pt(5, 9), image.Pt(4, 9), image.Pt(4, 9))
	goal := image.Pt(9, 9)
	g.playTick(Orders{goal: goal, moving: true})
	playTurns(t, g, 5)
	there := 0
	for i, u := range g.units {
		if u.to == goal {
			there++
		} else if tilesApart(u.to, goal) != 1 {
			t.Errorf("unit %d is on %v, not next to %v", i, u.to, goal)
		}
	}
	if there != defaultCapacity {
		t.Errorf("%d units are on the tile, want %d", there, defaultCapacity)
	}
}

func TestMove_OffThePathStopsOnTheClosestPathTile(t *testing.T) {
	g := followGame(t, CommandFollowBehind, image.Pt(3, 8), image.Pt(3, 8))
	for goal, want := range map[image.Point]image.Point{
		{X: 5, Y: 5}:  {X: 3, Y: 5},  // house
		{X: 1, Y: 11}: {X: 1, Y: 12}, // grass
	} {
		g.playTick(Orders{goal: goal, moving: true})
		playTurns(t, g, 15)
		if u := g.units[0]; u.to != want {
			t.Errorf("sent to %v: unit is on %v, want %v", goal, u.to, want)
		}
	}
}

func TestMove_OntoAnEnemyFightsWithoutTheAdventurer(t *testing.T) {
	g := skirmishGame(t, 1000, image.Pt(8, 9))
	g.units = armyOn(1, image.Pt(5, 9), image.Pt(4, 9))
	for _, u := range g.units {
		g.crowd.addUnit(u)
	}
	giveArmy(g.player, CommandFollowBehind, g.units...)
	g.player.x, g.player.y = unitPosition(image.Pt(1, 9))
	g.playTick(Orders{goal: image.Pt(8, 9), moving: true})
	for range 4 {
		playUntil(t, g, PhaseCombat)
		playUntil(t, g, PhaseSecond)
	}
	if g.units[0].to == g.units[1].to {
		t.Errorf("both units are on %v, want them spread out", g.units[0].to)
	}
	b := g.battle
	if len(b.fought) != 1 || len(b.fought[0].members) != 2 || b.fought[0].members[0].position != 1 {
		t.Fatalf("got fights %+v, want one with both units, from position 1", b.fought)
	}
	if b.tally(); b.army.strikes == 0 || b.army.members != 3 {
		t.Errorf("got stats %+v, want attacks, and the adventurer and both units counted", b.army)
	}
}

func TestAttach_OnlyOneArmyAtATime(t *testing.T) {
	a := adventurerOn(image.Pt(5, 5))
	first, second := NewUnit(testEntity, image.Pt(5, 5)), NewUnit(testEntity, image.Pt(5, 5))
	a.Command(CommandFollowInFront)
	a.Recruit([]*Unit{first})
	a.ToggleAttached()
	if first.army.command != CommandStop {
		t.Fatalf("detached army has command %v, want stop", first.army.command)
	}

	// Without an attached army, the next unit starts another.
	a.Recruit([]*Unit{first, second})
	if len(a.armies) != 2 || a.attached() != second.army || first.army == second.army {
		t.Fatalf("got armies %+v, want a second, attached one", a.armies)
	}
	if a.active != first.army {
		t.Error("the new army took over the player's commands")
	}

	a.ToggleAttached()
	if a.attached() != first.army || first.army.command != CommandFollowInFront || second.army.command != CommandStop {
		t.Errorf("got commands %v and %v, want only the first to follow, in front", first.army.command, second.army.command)
	}
	a.active = second.army
	a.Command(CommandFollowBehind)
	if a.attached() != second.army || first.army.attached() {
		t.Error("a command to follow didn't replace the attached army")
	}
}

func TestAttach_ShowsWhetherItCaughtUp(t *testing.T) {
	g := followGame(t, CommandStop, image.Pt(9, 12), image.Pt(0, 12))
	check := func(want string) {
		t.Helper()
		if got := g.armyLines()[1]; got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	check("Detached, stop")
	g.playTick(Orders{toggleAttached: true})
	check("Attached, catching up")
	playTurns(t, g, 6)
	check("Attached, following")
	g.playTick(Orders{goal: image.Pt(3, 12), moving: true})
	check("Detached, move to 3, 12")
}

func TestDetach_InTheMiddleOfAStep(t *testing.T) {
	g := followGame(t, CommandFollowBehind, image.Pt(9, 12), image.Pt(0, 12))
	playUntil(t, g, PhaseMain)
	for range ticksPerTile / 2 {
		g.playTick(Orders{})
	}
	g.playTick(Orders{toggleAttached: true})
	playUntil(t, g, PhaseCombat)
	checkStandingOn(t, g.units[0], image.Pt(1, 12))
}

func TestClick_SelectsAnArmy(t *testing.T) {
	g := followGame(t, CommandStop, image.Pt(9, 12), image.Pt(0, 12), image.Pt(3, 12), image.Pt(3, 12))
	g.player.leaveArmies()
	var armies []*Army
	for _, u := range g.units {
		armies = append(armies, giveArmy(g.player, CommandStop, u))
	}
	click := func(tile image.Point, want int) {
		t.Helper()
		g.click(corner(tile), &Orders{})
		if g.player.active != armies[want] {
			t.Errorf("click on %v selected %s, want %s", tile, g.player.active.name(), armies[want].name())
		}
	}
	click(image.Pt(0, 12), 0)
	click(image.Pt(7, 7), 0) // nobody there
	click(image.Pt(3, 12), 1)
	click(image.Pt(3, 12), 2)
	click(image.Pt(3, 12), 1)

	// Orders reach only that one.
	g.playTick(Orders{goal: image.Pt(7, 12), moving: true})
	if armies[0].command != CommandStop || armies[1].command != CommandMove || armies[2].command != CommandStop {
		t.Error("the order didn't go to the selected army alone")
	}
}

func TestFallen_EmptyArmyIsGone(t *testing.T) {
	a := adventurerOn(image.Pt(5, 5))
	units := armyOn(1, image.Pt(5, 5), image.Pt(5, 5))
	other := giveArmy(a, CommandStop, units[0])
	giveArmy(a, CommandFollowBehind, units[1])
	a.removeUnits(func(u *Unit) bool { return u == units[1] })
	if len(a.armies) != 1 || a.active != other || a.attached() != nil {
		t.Errorf("got armies %+v with %+v active", a.armies, a.active)
	}
	a.removeUnits(func(*Unit) bool { return true })
	if len(a.armies) != 0 || a.active != nil {
		t.Error("want no army left")
	}
	// Without an army, orders do nothing.
	a.Move(image.Pt(1, 1))
	a.ToggleAttached()
	a.Command(CommandMarch)
}

func TestArmyKeys(t *testing.T) {
	pressing := func(key ebiten.Key) func(ebiten.Key) bool {
		return func(k ebiten.Key) bool { return k == key }
	}
	if !shouldToggleAttached(pressing(ebiten.KeyT)) || shouldToggleAttached(pressing(ebiten.KeyB)) {
		t.Error("want T, and only T, to attach or detach")
	}
	if !shouldToggleBlocked(pressing(ebiten.KeyB)) || shouldToggleBlocked(pressing(ebiten.KeyT)) {
		t.Error("want B, and only B, to block or open a path")
	}
	for _, b := range newTestGame(t).buttons {
		if b.labelNow != nil {
			g := &Game{player: adventurerOn(image.Pt(1, 1))}
			for range 2 {
				if label := b.labelNow(g); len(label)*charWidth > b.area.Dx() || !strings.HasPrefix(label, b.label[:2]) {
					t.Errorf("label %q doesn't fit", label)
				}
				giveArmy(g.player, CommandFollowBehind, NewUnit(testEntity, image.Pt(1, 1)))
				g.phases.paused = true
			}
		}
	}
}
