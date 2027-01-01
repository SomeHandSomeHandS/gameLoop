package game

import (
	"image"
	"slices"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func corner(tile image.Point) image.Point {
	return tile.Mul(tileSize)
}

// press clicks the button that starts with key, and plays a tick with it.
func press(t *testing.T, g *Game, key string) {
	t.Helper()
	for _, b := range g.buttons {
		if b.label == key || strings.HasPrefix(b.label, key+" ") {
			var o Orders
			g.click(g.panelCorner().Add(b.area.Min), &o)
			g.playTick(o)
			return
		}
	}
	t.Fatalf("no button for %s", key)
}

func TestClick_OnlyOneStartActive(t *testing.T) {
	g := newTestGame(t)
	starts := g.levels.current.Starts
	if g.start != nil {
		t.Fatalf("%v is active from the beginning", *g.start)
	}
	g.click(corner(starts[0]), &Orders{})
	if !g.startActive(starts[0]) {
		t.Error("a click didn't activate the first one")
	}
	g.click(corner(starts[1]), &Orders{})
	if g.startActive(starts[0]) || !g.startActive(starts[1]) {
		t.Error("the second one didn't replace the first")
	}
	g.click(corner(image.Pt(7, 7)), &Orders{})
	if !g.startActive(starts[1]) {
		t.Error("a click on another tile changed the active one")
	}
	g.click(corner(starts[1]), &Orders{})
	if g.start != nil {
		t.Error("a second click didn't turn it off")
	}
}

func TestClick_ShowsTheArmyOnTheTile(t *testing.T) {
	g := skirmishGame(t, 100, image.Pt(6, 5), image.Pt(7, 5))
	g.enemies[1].hurt = 30
	unit := NewUnit(testEntity, image.Pt(5, 5))
	loner := NewUnit(testEntity, image.Pt(5, 5))
	g.addUnit(unit)
	g.addUnit(loner)
	g.player.enlist(unit, CommandFollowBehind, CommandStop)
	for _, tt := range []struct {
		tile image.Point
		want []string
	}{
		{image.Pt(6, 5), []string{"Enemies: 1 of 2 here", "HP 170/200"}},
		{image.Pt(5, 5), []string{" and Army 1: 2 of 2 here", "Unrecruited: 1 of 1 here", "HP 1/1, weight 0.00"}},
		{image.Pt(1, 8), []string{"Tile 1, 8", "Nobody is here"}},
	} {
		g.click(corner(tt.tile).Add(image.Pt(15, 15)), &Orders{})
		got := strings.Join(g.selectedLines(), "\n")
		for _, want := range tt.want {
			if !strings.Contains(got, want) {
				t.Errorf("%v: %q is missing in\n%s", tt.tile, want, got)
			}
		}
	}

	// A click in the panel leaves the tile selected.
	g.click(g.panelCorner(), &Orders{})
	if *g.selected != image.Pt(1, 8) {
		t.Errorf("a click in the panel selected %v", *g.selected)
	}
}

// emptyGame is a game without units and enemies, with its first starting position active.
func emptyGame(t *testing.T) *Game {
	t.Helper()
	g := newTestGame(t)
	g.units, g.enemies = nil, nil
	g.crowd = NewCrowd(g.levels.current.board, g.player, nil)
	g.start = &g.levels.current.Starts[0]
	return g
}

func TestQueue_InAnyPhaseButComesInAMainPhase(t *testing.T) {
	g := emptyGame(t)
	for p, want := range map[Phase]Phase{
		PhaseStart:   PhaseMain,
		PhaseStandby: PhaseMain,
		PhaseMain:    PhaseMain,
		PhaseCombat:  PhaseSecond,
		PhaseSecond:  PhaseSecond,
		PhaseEnd:     PhaseMain,
	} {
		g.startLevel()
		g.units, g.enemies = nil, nil
		g.crowd = NewCrowd(g.levels.current.board, g.player, nil)
		g.start = &g.levels.current.Starts[0]
		playUntil(t, g, p)
		g.queueUnit("Knight")
		g.queueUnit("Walker")
		for g.phases.current != want {
			g.playTick(Orders{})
			if len(g.units) != 0 {
				t.Fatalf("queued in %v: came in before %v", p, want)
			}
		}
		g.playTick(Orders{})
		if len(g.units) != 2 || len(g.queue) != 0 {
			t.Fatalf("queued in %v: got %d units and queue %v in %v, want 2 and none", p, len(g.units), g.queue, want)
		}
		if g.units[0].Name != "Knight" || g.units[1].Name != "Walker" || len(g.player.armies) != 1 || !slices.Equal(g.player.armies[0].units, g.units) {
			t.Errorf("queued in %v: want the knight first, and both in one army", p)
		}
		if got := g.player.armies[0].command; got != CommandMarch {
			t.Errorf("queued in %v: new army has command %v, want it to march", p, got)
		}
		if g.units[0].to != *g.start {
			t.Errorf("queued in %v: new unit is on %v, want %v", p, g.units[0].to, *g.start)
		}
	}
}

func TestQueue_NewUnitsCantMoveUntilStandbyIsOver(t *testing.T) {
	g := newTestGame(t)
	for _, phase := range []Phase{PhaseMain, PhaseSecond} {
		for _, late := range []bool{false, true} {
			g.startLevel()
			g.units, g.enemies = nil, nil
			g.crowd = NewCrowd(g.levels.current.board, g.player, nil)
			g.start = &g.levels.current.Starts[0]
			playUntil(t, g, phase)
			for late && g.phases.ticksLeft() > 1 {
				g.playTick(Orders{})
			}
			g.queueUnit("Knight")
			g.playTick(Orders{})
			if len(g.units) != 1 {
				t.Fatalf("%v: got %d units, want 1", phase, len(g.units))
			}
			u, x, y := g.units[0], g.units[0].x, g.units[0].y
			for turn := g.phases.turn; g.phases.turn == turn || g.phases.current != PhaseMain; {
				g.playTick(Orders{})
				if u.x != x || u.y != y || u.moving {
					t.Fatalf("%v: moved in %v, before the next main phase", phase, g.phases.current)
				}
			}
			playUntil(t, g, PhaseCombat)
			if u.x == x && u.y == y {
				t.Errorf("%v: still hasn't moved after the next main phase", phase)
			}
		}
	}
}

func TestQueue_WaitsForAStart(t *testing.T) {
	g := emptyGame(t)
	start := g.start
	g.start = nil
	press(t, g, "Knight")
	playUntil(t, g, PhaseCombat)
	if len(g.units) != 0 || len(g.queue) != 1 {
		t.Fatalf("got %d units and %d queued without a starting position, want 0 and 1", len(g.units), len(g.queue))
	}
	g.start = start
	playUntil(t, g, PhaseSecond)
	g.playTick(Orders{})
	if len(g.units) != 1 {
		t.Error("didn't come in the next main phase")
	}
}

func TestQueue_KeepsToTheLimits(t *testing.T) {
	g := emptyGame(t)
	starts := g.levels.current.Starts
	for range queueMax + 3 {
		g.queueUnit("Knight")
	}
	if len(g.queue) != queueMax {
		t.Errorf("got %d in the queue, want %d", len(g.queue), queueMax)
	}
	playUntil(t, g, PhaseSecond)
	g.playTick(Orders{})
	if len(g.units) != defaultCapacity || len(g.queue) != queueMax-defaultCapacity {
		t.Errorf("got %d units and %d still queued, want %d and the rest", len(g.units), len(g.queue), defaultCapacity)
	}
	for i := range starts {
		g.start = &starts[i]
		for range 10 {
			g.playTick(Orders{newUnit: true})
		}
	}
	if got := g.crowd.friendlyCount(); got > friendlyCap {
		t.Errorf("friendly units count %d, more than the cap of %d", got, friendlyCap)
	}
}

func TestQueue_UndoAndShift(t *testing.T) {
	g := emptyGame(t)
	g.playTick(Orders{newUnit: true})
	press(t, g, "Knight")
	g.playTick(Orders{newUnit: true})
	if want := []queued{{"Walker", CommandMarch}, {"Knight", CommandMarch}, {"Knight", CommandMarch}}; !slices.Equal(g.queue, want) {
		t.Fatalf("got queue %v, want %v", g.queue, want)
	}
	press(t, g, "Undo")
	if want := []queued{{"Walker", CommandMarch}, {"Knight", CommandMarch}}; !slices.Equal(g.queue, want) {
		t.Errorf("got queue %v after undo, want %v", g.queue, want)
	}
	press(t, g, "N")
	if len(g.queue) != 0 {
		t.Error("the queue is still there on a new map")
	}
}

func TestQueueLine_Fits(t *testing.T) {
	g := newTestGame(t)
	for _, name := range append([]string{"A rather long unit name"}, g.entities.recruits...) {
		g.queue = nil
		g.nextNewCommand()
		for range queueMax {
			g.queueUnit(name)
			if line := g.queueLine(); 5+len(line)*charWidth > g.panelCorner().X {
				t.Errorf("%q is too long", line)
			}
		}
	}
}

func TestStart_IsOffOnANewMap(t *testing.T) {
	g := newTestGame(t)
	g.click(corner(g.levels.current.Starts[0]), &Orders{})
	press(t, g, "N")
	if g.start != nil || g.selected != nil {
		t.Error("the last map's starting position or tile is still set")
	}
}

func TestButtons_DoWhatTheirKeysDo(t *testing.T) {
	g := newTestGame(t)
	g.click(corner(g.levels.current.Starts[0]), &Orders{})
	press(t, g, "2")
	if g.player.formation != CommandFollowInFront {
		t.Error("the command didn't work in the start phase")
	}
	playUntil(t, g, PhaseStandby)
	g.player.x, g.player.y = g.units[0].x, g.units[0].y
	press(t, g, "R")
	army := g.player.attached()
	if army == nil || army.command != CommandFollowInFront {
		t.Fatalf("got army %+v, want one that follows in front", army)
	}
	recruited := len(army.units)
	press(t, g, "3")
	if army.command != CommandStop {
		t.Errorf("army has command %v, want stop", army.command)
	}
	press(t, g, "T")
	if !army.attached() {
		t.Error("the army wasn't attached")
	}
	playUntil(t, g, PhaseSecond)
	press(t, g, "New:")
	press(t, g, "Walker")
	if got := len(army.units); got != recruited+1 {
		t.Errorf("army has %d units, want %d", got, recruited+1)
	}
}

func TestRotate(t *testing.T) {
	g := followGame(t, CommandStop, image.Pt(9, 12), image.Pt(7, 12), image.Pt(7, 12), image.Pt(7, 12))
	army := g.player.active
	a, b, c := army.units[0], army.units[1], army.units[2]
	check := func(when string, want ...*Unit) {
		t.Helper()
		if !slices.Equal(army.units, want) {
			t.Errorf("%s: wrong positions", when)
		}
	}
	press(t, g, "E")
	check("right", b, c, a)
	press(t, g, "Q")
	press(t, g, "Q")
	check("left twice", c, a, b)

	a.Name, a.Health, a.hurt = "Second", 50, 20
	if roster := army.roster(); !strings.HasSuffix(roster[0], "front") || roster[1] != "2 Second 30/50" || len(roster) != 3 {
		t.Errorf("got roster %q", roster)
	}

	playUntil(t, g, PhaseCombat)
	press(t, g, "E")
	check("in combat", c, a, b)
	playUntil(t, g, PhaseEnd)
	check("after combat", a, b, c)
}

func TestPanel_EverythingFits(t *testing.T) {
	g := newBossGame(t)
	for i, b := range g.buttons {
		if !b.area.In(image.Rect(0, 0, panelWidth, panelHeight)) {
			t.Errorf("%q is at %v, outside the panel", b.label, b.area)
		}
		if len(b.label)*charWidth > b.area.Dx() {
			t.Errorf("%q is too long for its button", b.label)
		}
		for _, other := range g.buttons[:i] {
			if b.area.Overlaps(other.area) {
				t.Errorf("%q overlaps %q", b.label, other.label)
			}
		}
	}

	check := func(part string, lines []string, top, bottom int) {
		t.Helper()
		if top+len(lines)*panelLine > bottom {
			t.Errorf("%s: %d lines don't fit", part, len(lines))
		}
		for _, line := range lines {
			if len(line) > panelChars {
				t.Errorf("%s: %q is longer than %d", part, line, panelChars)
			}
		}
	}
	check("help", helpLines, battleTop, recruitTop)

	g.start = &g.levels.current.Starts[0]
	g.selected = g.start
	loner := NewUnit(g.entities.units[startUnit], *g.start)
	g.addUnit(loner)
	g.player.x, g.player.y = loner.x, loner.y
	giveArmy(g.player, CommandStop, loner).number = 10
	// Several armies on one tile are more than fit with all their details.
	for range 2 {
		u := NewUnit(g.entities.units[startUnit], *g.start)
		g.addUnit(u)
		giveArmy(g.player, CommandMove, u).goal = *g.start
	}
	g.player.Recruit(g.units)
	for range 2 {
		for range 3 * 700 {
			g.playTick(Orders{newUnit: true})
			message, _ := g.nextRecruit()
			check("recruiting", []string{message}, recruitTop, unitsTop)
			check("phase", g.phaseLines(), phaseTop, barTop)
			if left := g.phaseLines()[1]; panelLeft+len(left)*charWidth > pauseLeft {
				t.Errorf("%q runs into the button", left)
			}
			check("army", g.armyLines(), armyTop, tileTop)
			for _, army := range g.player.armies {
				if status := army.lines(g.route)[1]; panelLeft+len(status)*charWidth > attachLeft {
					t.Errorf("%q runs into the button", status)
				}
				for _, line := range army.roster() {
					if panelLeft+len(line)*charWidth > rotateLeft {
						t.Errorf("%q runs into the button", line)
					}
				}
			}
			check("tile", g.selectedLines(), tileTop, battleTop)
			if b := g.liveBattle(); b != nil {
				check("battle", b.lines(), battleTop, recruitTop)
			}
		}
		g.start = nil
	}
	g.selected = &g.boss.on
	check("boss", g.selectedLines(), tileTop, battleTop)
}

func TestTimeLeft(t *testing.T) {
	g := newTestGame(t)
	playUntil(t, g, PhaseStandby)
	if got, want := g.timeLeft(), "Main in 3.0 s"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	for range 90 {
		g.playTick(Orders{})
	}
	if got, want := g.timeLeft(), "Main in 1.5 s"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestKeys(t *testing.T) {
	for name, tt := range map[string]struct {
		pressed func(func(ebiten.Key) bool) bool
		keys    []ebiten.Key
	}{
		"end":        {shouldEndGame, []ebiten.Key{ebiten.KeyEscape}},
		"next level": {shouldChangeLevel, []ebiten.Key{ebiten.KeyN}},
		"retry":      {shouldRetry, []ebiten.Key{ebiten.KeyEnter, ebiten.KeyNumpadEnter}},
		"pause":      {shouldTogglePause, []ebiten.Key{ebiten.KeyP}},
		"skip":       {shouldSkipPhase, []ebiten.Key{ebiten.KeyK}},
		"reinforce":  {shouldReinforce, []ebiten.Key{ebiten.KeyF}},
		"swap":       {shouldSwap, []ebiten.Key{ebiten.KeyG}},
		"new unit":   {shouldRecruitNew, []ebiten.Key{ebiten.KeyShiftLeft, ebiten.KeyShiftRight}},
	} {
		for _, key := range tt.keys {
			if !tt.pressed(func(k ebiten.Key) bool { return k == key }) {
				t.Errorf("%s: %v doesn't work", name, key)
			}
		}
		if tt.pressed(func(k ebiten.Key) bool { return k == ebiten.KeySpace || k == ebiten.KeyE || k == ebiten.KeyQ }) {
			t.Errorf("%s: Space or E works too", name)
		}
	}
}
