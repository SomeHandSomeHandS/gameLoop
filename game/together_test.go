package game

import (
	"image"
	"testing"
)

// columnGame returns a game on the simple map, where the path is a single column, without
// enemies. The adventurer is on tile at and follows it with an army on the other tiles.
func columnGame(t *testing.T, at image.Point, tiles ...image.Point) *Game {
	t.Helper()
	g := newGameOn(t, "simple layer")
	g.enemies, g.boss = nil, nil
	g.units = armyOn(1, tiles...)
	g.crowd = NewCrowd(g.levels.current.board, g.player, g.units)
	g.player.x, g.player.y = unitPosition(at)
	g.player.heading = DirUp
	giveArmy(g.player, CommandFollowBehind, g.units...)
	return g
}

// checkOnPath fails if any unit is off the sprite path, also between two tiles.
func checkOnPath(t *testing.T, g *Game) {
	t.Helper()
	for i, u := range g.units {
		if path := g.levels.current.board.SpritePath; !path(u.from) || !path(u.to) || !path(u.tile()) {
			t.Fatalf("unit %d is off the path, between %v and %v", i, u.from, u.to)
		}
	}
}

func TestTogether_KeepsFormation(t *testing.T) {
	g := columnGame(t, image.Pt(7, 7), image.Pt(7, 12), image.Pt(7, 13), image.Pt(7, 14))
	// The slow one is in the middle, and everyone keeps to its speed.
	for i, speed := range []float64{2, 1, 1.5} {
		g.units[i].Speed = speed
	}
	for range 2 {
		playUntil(t, g, PhaseMain)
		from := g.units[0].to
		for g.phases.current == PhaseMain {
			g.playTick(Orders{})
			checkOnPath(t, g)
			for i, u := range g.units {
				if u.x != g.units[0].x || u.y != g.units[0].y+float64(i*tileSize) {
					t.Fatalf("unit %d left the line: it is at %v, and the first one at %v", i, u.y, g.units[0].y)
				}
			}
		}
		if moved := tilesApart(from, g.units[0].to); moved != int(tilesPerTurn(1)) {
			t.Errorf("the army moved %d tiles, want %v", moved, tilesPerTurn(1))
		}
	}
	for i, u := range g.units {
		checkStandingOn(t, u, image.Pt(7, 8+i))
	}
}

func TestTogether_FirstOnesWaitForTheLast(t *testing.T) {
	g := columnGame(t, image.Pt(7, 5), image.Pt(7, 9), image.Pt(7, 14))
	first, last := g.units[0], g.units[1]
	for first.to.Y == 9 {
		playUntil(t, g, PhaseMain)
		for g.phases.current == PhaseMain && first.to.Y == 9 {
			g.playTick(Orders{})
		}
	}
	if last.from != image.Pt(7, 10) {
		t.Fatalf("the first unit set off when the last one was on %v, want right behind it", last.from)
	}
	playTurns(t, g, 3)
	checkStandingOn(t, first, image.Pt(7, 6))
	checkStandingOn(t, last, image.Pt(7, 7))
}

func TestTogether_FullTilesDontSplitTheArmy(t *testing.T) {
	// Six units fill two tiles, one behind the other.
	a, b := image.Pt(7, 13), image.Pt(7, 14)
	g := columnGame(t, image.Pt(7, 5), a, a, a, b, b, b)
	goal := image.Pt(7, 6)
	g.playTick(Orders{goal: goal, moving: true})
	for turns := 0; g.units[5].to.Y > 7; turns++ {
		if turns == 6 {
			t.Fatalf("the last unit only got to %v", g.units[5].to)
		}
		playUntil(t, g, PhaseMain)
		for g.phases.current == PhaseMain {
			g.playTick(Orders{})
			checkCapacity(t, g.crowd)
			if gap := g.units[5].to.Y - g.units[0].to.Y; gap > 2 {
				t.Fatalf("the army is %d tiles apart", gap)
			}
		}
	}
}

func TestTogether_NeverLeavesThePath(t *testing.T) {
	g := columnGame(t, image.Pt(7, 8), image.Pt(7, 9), image.Pt(7, 10), image.Pt(7, 11))
	grass := image.Pt(12, 9)
	for _, o := range []Orders{
		{dir: DirRight, walking: true},
		{goal: grass, moving: true},
		{command: CommandMarch, commanding: true},
		{command: CommandFollowInFront, commanding: true},
		{dir: DirDown, walking: true},
	} {
		playUntil(t, g, PhaseStandby)
		for range phases[PhaseStandby].ticks + phases[PhaseMain].ticks {
			g.playTick(o)
			checkOnPath(t, g)
			// Give an order only once, but keep walking.
			if !o.walking {
				o = Orders{}
			}
		}
	}
}

func TestTogether_PassesTheLeaderInFormation(t *testing.T) {
	g := columnGame(t, image.Pt(7, 9), image.Pt(7, 10), image.Pt(7, 11))
	g.player.heading = DirDown
	playTurns(t, g, 4)
	// The first one went the furthest, so nobody had to wait.
	checkStandingOn(t, g.units[0], image.Pt(7, 7))
	checkStandingOn(t, g.units[1], image.Pt(7, 8))
}

func TestPursuit(t *testing.T) {
	g := columnGame(t, image.Pt(7, 7), image.Pt(7, 13), image.Pt(7, 14))
	army := g.player.active
	check := func(when string, want pursuit, status string) {
		t.Helper()
		got, _ := army.pursuit(g.route)
		if got != want {
			t.Errorf("%s: got pursuit %d, want %d", when, got, want)
		}
		if got := army.lines(g.route)[1]; got != status {
			t.Errorf("%s: got status %q, want %q", when, got, status)
		}
	}
	const with, catchingUp, cutOff = "Attached, following", "Attached, catching up", "Attached, can't get there"
	put := func(p image.Point) { g.player.x, g.player.y = unitPosition(p) }

	check("far behind", pursuitCatchingUp, catchingUp)
	if _, last := army.pursuit(g.route); last != g.units[1] {
		t.Error("the sign isn't over the last unit")
	}
	playTurns(t, g, 5)
	check("in line", pursuitWith, with)

	put(image.Pt(8, 7))
	check("adventurer next to the path", pursuitWith, with)
	put(image.Pt(11, 7))
	check("adventurer on the grass", pursuitCutOff, cutOff)
	playTurns(t, g, 2)
	check("as close as it gets", pursuitCutOff, cutOff)
	checkOnPath(t, g)

	put(image.Pt(7, 13))
	check("adventurer back on the path", pursuitCatchingUp, catchingUp)
	g.toggleBlocked(image.Pt(7, 11))
	check("path blocked", pursuitCutOff, cutOff)
	g.toggleBlocked(image.Pt(7, 11))
	check("path open again", pursuitCatchingUp, catchingUp)

	g.player.ToggleAttached()
	check("detached", pursuitWith, "Detached, stop")
}

func TestPursuit_ArmyInTheWay(t *testing.T) {
	block := image.Pt(7, 10)
	g := columnGame(t, image.Pt(7, 7), block, block, block)
	stopped := g.units
	g.player.ToggleAttached()
	late := NewUnit(testEntity, image.Pt(7, 13))
	g.addUnit(late)
	army := giveArmy(g.player, CommandFollowBehind, late)
	playTurns(t, g, 3)
	if got, _ := army.pursuit(g.route); got != pursuitCutOff {
		t.Errorf("got pursuit %d behind a full tile, want %d", got, pursuitCutOff)
	}
	checkStandingOn(t, late, image.Pt(7, 11))
	// It goes on once there is room.
	for _, u := range stopped {
		*u = Unit{Entity: u.Entity, army: u.army, from: image.Pt(7, 14), to: image.Pt(7, 14)}
		u.x, u.y = unitPosition(u.to)
	}
	playTurns(t, g, 3)
	checkStandingOn(t, late, image.Pt(7, 8))
}

func TestSigns(t *testing.T) {
	for _, art := range [][]string{catchingUpArt, cutOffArt} {
		for _, row := range art {
			if len(row) != len(art[0]) {
				t.Errorf("row %q isn't as wide as the first", row)
			}
		}
	}
	if catchingUpImage == cutOffImage {
		t.Error("the two signs are the same")
	}
}
