package game

import (
	"image"
	"math/rand/v2"
	"slices"
	"testing"
)

// armiesGame returns a game on the simple map, where the path is a single column, without enemies.
// The adventurer is out of the way, and has one army with command for each list of tiles.
func armiesGame(t *testing.T, command Command, armies ...[]image.Point) *Game {
	t.Helper()
	g := newGameOn(t, "simple layer")
	g.enemies, g.boss, g.units = nil, nil, nil
	g.crowd = NewCrowd(g.levels.current.board, g.player, nil)
	g.aimRoute()
	g.player.x, g.player.y = unitPosition(image.Pt(1, 1))
	for _, tiles := range armies {
		units := armyOn(1, tiles...)
		for _, u := range units {
			g.addUnit(u)
		}
		giveArmy(g.player, command, units...)
	}
	return g
}

// stack returns n times the tile of the column that is y down.
func stack(n, y int) []image.Point {
	return slices.Repeat([]image.Point{{X: 7, Y: y}}, n)
}

func checkArmyOn(t *testing.T, army *Army, y int) {
	t.Helper()
	for _, u := range army.units {
		checkStandingOn(t, u, image.Pt(7, y))
	}
}

func TestHold_ArmiesLineUpAndMoveUp(t *testing.T) {
	// There would be room for one on the tile ahead.
	g := armiesGame(t, CommandMarch, stack(2, 9), stack(1, 11), stack(1, 12))
	first, second, third := g.player.armies[0], g.player.armies[1], g.player.armies[2]
	playTurns(t, g, 3)
	checkArmyOn(t, first, 5)
	checkArmyOn(t, second, 6)
	checkArmyOn(t, third, 7)

	for _, u := range first.units {
		u.hurt = u.Health
	}
	playTurns(t, g, 3)
	checkArmyOn(t, second, 5)
	checkArmyOn(t, third, 6)
}

func TestHold_OtherOrdersToo(t *testing.T) {
	g := armiesGame(t, CommandStop, stack(1, 8), stack(1, 12))
	g.playTick(Orders{goal: image.Pt(7, 8), moving: true})
	playTurns(t, g, 2)
	checkArmyOn(t, g.player.armies[1], 9)

	loner := NewUnit(testEntity, image.Pt(7, 13))
	g.addUnit(loner)
	playTurns(t, g, 3)
	checkStandingOn(t, loner, image.Pt(7, 10))
}

func TestHold_ArmiesThatMeetStop(t *testing.T) {
	g := armiesGame(t, CommandStop, stack(1, 7), stack(1, 12))
	g.player.active = g.player.armies[0]
	g.player.Move(image.Pt(7, 13))
	g.player.active = g.player.armies[1]
	g.player.Move(image.Pt(7, 6))
	playTurns(t, g, 4)
	a, b := g.units[0], g.units[1]
	if a.to.Y+1 != b.to.Y || a.moving || b.moving {
		t.Errorf("armies are on %v and %v, want them face to face", a.to, b.to)
	}
}

func TestHold_DoesntTurnBackBehindAMovingArmy(t *testing.T) {
	// The split map has another way for those who can't go on.
	g := newGameOn(t, "split layer")
	g.enemies, g.boss, g.units = nil, nil, nil
	g.crowd = NewCrowd(g.levels.current.board, g.player, nil)
	g.aimRoute()
	// The one in the back is listed first.
	for _, y := range []int{38, 37, 36} {
		u := NewUnit(g.entities.units["Knight"], image.Pt(14, y))
		g.addUnit(u)
		giveArmy(g.player, CommandMarch, u)
	}
	passed := map[int]bool{}
	for range 12 {
		playUntil(t, g, PhaseMain)
		left := []int{}
		for _, u := range g.units {
			left = append(left, g.route.stepsFrom(u.to))
		}
		for g.phases.current == PhaseMain {
			g.playTick(Orders{})
			for i, u := range g.units {
				if steps := g.route.stepsFrom(u.to); steps > left[i] {
					t.Fatalf("unit %d turned back to %v", i, u.to)
				} else {
					left[i] = steps
				}
				if u.to.Y == 20 {
					passed[u.to.X] = true
				}
			}
		}
	}
	if len(passed) != 1 {
		t.Errorf("armies passed columns %v, want only one", passed)
	}
	for i, u := range g.units {
		if want := image.Pt(14, 7-i); u.to != want {
			t.Errorf("unit %d is on %v, want %v", i, u.to, want)
		}
	}
}

func TestReinforce(t *testing.T) {
	g := armiesGame(t, CommandStop, stack(3, 9), stack(1, 8), stack(1, 10))
	back, front, last := g.player.armies[0], g.player.armies[1], g.player.armies[2]
	g.player.active = front
	first, second, third := back.units[0], back.units[1], back.units[2]
	playUntil(t, g, PhaseStandby)
	press(t, g, "F")
	if !front.reinforcing || len(front.units) != 1 {
		t.Fatal("want the order to wait for the main phase")
	}
	playUntil(t, g, PhaseCombat)
	if !slices.Equal(front.units[1:], []*Unit{first, second}) || !slices.Equal(back.units, []*Unit{third}) {
		t.Fatalf("armies have %d and %d units, want the first two to have joined", len(front.units), len(back.units))
	}
	checkArmyOn(t, front, 8)
	checkArmyOn(t, back, 9)
	checkArmyOn(t, last, 10)
	if front.reinforcing {
		t.Error("the order is still on for a full army")
	}
	g.player.Reinforce()
	if front.reinforcing {
		t.Error("a full army can be reinforced")
	}
}

func TestReinforce_WaitsForAnArmyNextToIt(t *testing.T) {
	g := armiesGame(t, CommandMarch, stack(1, 5), stack(1, 14))
	front, back := g.player.armies[0], g.player.armies[1]
	back.units[0].Speed = 1
	g.player.active = front
	g.playTick(Orders{reinforce: true})
	playTurns(t, g, 2)
	if !front.reinforcing || len(front.units) != 1 {
		t.Fatal("the order is off before anyone was close")
	}
	playTurns(t, g, 4)
	if front.reinforcing || len(front.units) != 2 || !slices.Equal(g.player.armies, []*Army{front}) {
		t.Fatalf("got %d units in %d armies, want all in one", len(front.units), len(g.player.armies))
	}
	checkArmyOn(t, front, 5)
}

func TestReinforce_CallOffAndNewUnits(t *testing.T) {
	g := armiesGame(t, CommandStop, stack(1, 9), stack(1, 8))
	front := g.player.active
	g.playTick(Orders{reinforce: true})
	g.playTick(Orders{reinforce: true})
	playTurns(t, g, 1)
	if len(front.units) != 1 {
		t.Fatal("reinforced after it was called off")
	}
	playUntil(t, g, PhaseMain)
	g.player.armies[0].units[0].waiting = true
	g.playTick(Orders{reinforce: true})
	playUntil(t, g, PhaseSecond)
	if len(front.units) != 1 {
		t.Error("a new unit moved before it could")
	}
}

func TestSwap(t *testing.T) {
	g := armiesGame(t, CommandStop, stack(3, 9), stack(2, 8))
	back, front := g.player.armies[0], g.player.armies[1]
	fresh, hurt := back.units[0], front.units[0]
	playUntil(t, g, PhaseCombat)
	press(t, g, "G")
	if front.swapWith != back || front.units[0] != hurt {
		t.Fatal("want the order to wait for the second main phase")
	}
	_, y := hurt.drawnFeet()
	playUntil(t, g, PhaseSecond)
	g.playTick(Orders{})
	if front.units[0] != fresh || back.units[0] != hurt || fresh.army != front || hurt.army != back {
		t.Fatal("the units in front didn't change places")
	}
	if _, now := hurt.drawnFeet(); now < y-1 || now > y+1 {
		t.Errorf("unit jumped from %v to %v", y, now)
	}
	playUntil(t, g, PhaseStart)
	checkArmyOn(t, front, 8)
	checkArmyOn(t, back, 9)
	if hurt.shift.y > float64(rowBottom) {
		t.Error("the unit hasn't slid to its place")
	}

	// Only once for each order.
	playTurns(t, g, 1)
	if front.units[0] != fresh {
		t.Error("swapped again without an order")
	}
}

func TestSwap_ChooseFromSeveral(t *testing.T) {
	g := armiesGame(t, CommandStop, stack(1, 7), stack(1, 9), stack(1, 11), stack(1, 8))
	above, below, far, active := g.player.armies[0], g.player.armies[1], g.player.armies[2], g.player.active
	playUntil(t, g, PhaseSecond)
	u, v := active.units[0], below.units[0]
	press(t, g, "G")
	if !g.choosing || active.swapWith != nil {
		t.Fatal("want the player to choose")
	}
	if got := g.armyLines()[1]; panelLeft+len(got)*charWidth > attachLeft {
		t.Errorf("%q runs into the button", got)
	}
	g.click(corner(far.units[0].to), &Orders{})
	if g.choosing || active.swapWith != nil || g.player.active != active {
		t.Error("a click on an army that is too far didn't just call it off")
	}
	press(t, g, "G")
	g.click(corner(image.Pt(7, 9)), &Orders{})
	g.playTick(Orders{})
	if active.units[0] != v || below.units[0] != u || above.units[0] == u {
		t.Error("didn't swap with the chosen army")
	}
}

func TestSwap_KeepsToTheLimits(t *testing.T) {
	g := armiesGame(t, CommandStop, stack(1, 9), stack(3, 8))
	large, active := g.player.armies[0].units[0], g.player.active
	large.Size = SizeLarge
	if got := g.player.swapPartners(); len(got) != 0 {
		t.Error("an army can take in a unit that is too large")
	}
	large.Size = SizeMedium
	if got := g.player.swapPartners(); len(got) != 1 {
		t.Error("want to be able to swap medium units")
	}
	large.waiting = true
	if got := g.player.swapPartners(); len(got) != 0 {
		t.Error("a new unit can swap")
	}
	large.waiting = false
	// The other army is gone by the time of the swap.
	front := active.units[0]
	playUntil(t, g, PhaseStandby)
	g.playTick(Orders{swap: true})
	large.putOn(image.Pt(7, 12))
	playUntil(t, g, PhaseEnd)
	if active.units[0] != front || active.swapWith != nil {
		t.Error("swapped with an army that isn't next to it")
	}
}

func TestQueue_Commands(t *testing.T) {
	g := emptyGame(t)
	for range 3 {
		g.queueUnit("Knight")
		g.nextNewCommand()
	}
	playUntil(t, g, PhaseSecond)
	g.playTick(Orders{})
	var got []Command
	for _, u := range g.units {
		got = append(got, u.army.command)
	}
	if want := []Command{CommandMarch, CommandFollowBehind, CommandStop}; !slices.Equal(got, want) {
		t.Errorf("got commands %v, want %v", got, want)
	}
	g.nextNewCommand()
	g.startLevel()
	if g.newCommand != CommandMarch {
		t.Error("new units don't march by default on a new map")
	}
}

func TestQueue_NewArmyMarchesOnAndTheNextFollows(t *testing.T) {
	g := newGameOn(t, "simple layer")
	g.units = nil
	g.crowd = NewCrowd(g.levels.current.board, g.player, nil)
	g.crowd.addEnemies(g.enemies)
	for _, e := range g.enemies {
		e.Health = 100000
	}
	g.start = &g.levels.current.Starts[0]
	for range 6 {
		g.queueUnit("Knight")
	}
	g.player.x, g.player.y = unitPosition(image.Pt(1, 1))
	playTurns(t, g, 4)
	if len(g.player.armies) != 2 {
		t.Fatalf("got %d armies, want 2", len(g.player.armies))
	}
	// The guards are on 6.
	checkArmyOn(t, g.player.armies[0], 7)
	checkArmyOn(t, g.player.armies[1], 8)
}

// TestArmies_RandomOrders plays the shipped maps with random orders of all kinds.
func TestArmies_RandomOrders(t *testing.T) {
	t.Chdir("..")
	for seed := range uint64(5) {
		rng := rand.New(rand.NewPCG(seed, 1))
		g, err := NewGame()
		if err != nil {
			t.Fatal(err)
		}
		for range seed % uint64(len(levelFiles)) {
			g.nextLevel()
		}
		g.player.Health = 1000000
		starts := g.levels.current.Starts
		path := g.levels.current.board.SpritePath
		reinforced, swapped := 0, 0
		for tick := range 12 * 862 {
			var o Orders
			if tick%7 == 0 {
				switch rng.IntN(9) {
				case 0:
					o.reinforce = true
				case 1:
					o.swap = true
				case 2:
					o.command, o.commanding = Command(rng.IntN(4)), true
				case 3:
					o.goal, o.moving = tileAt(rng.IntN(tilesPerLayer)), true
				case 4:
					o.rotate = 1
				case 5:
					g.nextNewCommand()
					g.start = &starts[rng.IntN(len(starts))]
					g.queueUnit([]string{"Walker", "Knight"}[rng.IntN(2)])
				default:
					if len(g.player.armies) > 0 {
						g.player.active = g.player.armies[rng.IntN(len(g.player.armies))]
						g.choosing = false
					}
				}
			}
			before := map[*Unit]image.Point{}
			armies := map[*Unit]*Army{}
			for _, u := range g.units {
				before[u], armies[u] = u.to, u.army
			}
			second := g.phases.current == PhaseSecond
			main := g.phases.current == PhaseMain
			// Looking ahead takes most of the time, and isn't what this is about.
			g.outlookAge = -outlookTicks
			g.playTick(o)
			checkCapacity(t, g.crowd)
			for i, u := range g.units {
				at, ok := before[u]
				if !ok {
					continue
				}
				if armies[u] != nil && armies[u] != u.army {
					if second {
						swapped++
					} else {
						reinforced++
					}
				} else if u.to != at && u.blocker(u.to) != nil {
					t.Fatalf("seed %d: unit %d walked onto another army's tile %v", seed, i, u.to)
				}
				if !path(u.from) || !path(u.to) || main && g.phases.current != PhaseMain && !u.arrived() {
					t.Fatalf("seed %d: unit %d is between %v and %v", seed, i, u.from, u.to)
				}
			}
			for _, army := range g.player.armies {
				if len(army.units) == 0 || !fit(army.units) {
					t.Fatalf("seed %d: %s has %d units", seed, army.name(), len(army.units))
				}
				for _, u := range army.units {
					if u.army != army || !slices.Contains(g.units, u) {
						t.Fatalf("seed %d: a unit of %s isn't in it", seed, army.name())
					}
				}
			}
		}
		t.Logf("seed %d: %d units reinforced and %d swapped", seed, reinforced, swapped)
	}
}
