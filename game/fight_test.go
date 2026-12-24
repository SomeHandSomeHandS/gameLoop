package game

import (
	"image"
	"slices"
	"strings"
	"testing"
)

// around returns the first n tiles around p.
func around(p image.Point, n int) []image.Point {
	var tiles []image.Point
	for y := -1; y <= 1; y++ {
		for x := -1; x <= 1; x++ {
			if q := p.Add(image.Pt(x, y)); q != p && len(tiles) < n {
				tiles = append(tiles, q)
			}
		}
	}
	return tiles
}

func TestNewBattle_FindsEachArmyWithEachEnemy(t *testing.T) {
	a := adventurerOn(image.Pt(5, 5))
	member, loner := NewUnit(fighter(5, 0), image.Pt(5, 5)), NewUnit(fighter(5, 0), image.Pt(7, 5))
	a.Recruit([]*Unit{member})
	near, both, far := image.Pt(4, 5), image.Pt(6, 5), image.Pt(12, 12)
	enemies := testEnemies(100, near, both, far)

	b := newBattle(1, a, []*Unit{member, loner}, enemies)
	want := []struct {
		side  *side
		enemy *Enemy
	}{{&b.army, enemies[0]}, {&b.army, enemies[1]}, {&b.unrecruited, enemies[1]}}
	if len(b.waiting) != len(want) {
		t.Fatalf("got %d fights, want %d", len(b.waiting), len(want))
	}
	for i, w := range want {
		if f := b.waiting[i]; f.side != w.side || f.enemy != w.enemy {
			t.Errorf("fight %d is %s against the enemy on %v", i, f.side.name, f.enemy.on)
		}
	}
	for _, e := range enemies {
		if e.hurt != 0 {
			t.Error("finding the fights already hurt an enemy")
		}
	}
}

func TestBattle_RunsUpToThreeFightsAtOnce(t *testing.T) {
	for fights, rounds := range map[int]int{0: 0, 1: 1, 3: 1, 4: 2, 6: 2, 7: 3, 8: 3} {
		a := adventurerOn(image.Pt(5, 5))
		a.Entity.Stats = fighter(10, 0).Stats
		a.Health = 100
		enemies := testEnemies(100, around(image.Pt(5, 5), fights)...)
		_, b := fightNow(a, nil, enemies)
		if len(b.fought) != fights || b.rounds != rounds || len(b.waiting) != 0 {
			t.Errorf("%d fights: %d fought in %d rounds, want %d rounds", fights, len(b.fought), b.rounds, rounds)
		}
		for _, e := range enemies {
			if e.hurt != 10 {
				t.Errorf("%d fights: enemy lost %d, want 10", fights, e.hurt)
			}
		}
	}
}

func TestNextRound_PicksAgainFromValidFights(t *testing.T) {
	a := adventurerOn(image.Pt(5, 5))
	enemies := testEnemies(100, around(image.Pt(5, 5), 6)...)
	b := newBattle(1, a, nil, enemies)

	round, rest := nextRound(b.waiting)
	if !slices.Equal(round, b.waiting[:3]) || !slices.Equal(rest, b.waiting[3:]) {
		t.Fatalf("got %d fights and %d waiting, want the first 3 and the last 3", len(round), len(rest))
	}
	// An enemy that fell in the first round leaves one fight less.
	enemies[3].hurt = 100
	round, rest = nextRound(rest)
	if !slices.Equal(round, b.waiting[4:]) || len(rest) != 0 {
		t.Fatalf("got %d fights and %d waiting, want the last 2 and none", len(round), len(rest))
	}
}

func TestBattle_SkipsFightsWithDefeatedEnemies(t *testing.T) {
	// The army defeats all three in the first round, so the others' fights are off.
	a := adventurerOn(image.Pt(5, 5))
	a.Entity.Stats = fighter(50, 0).Stats
	loner := NewUnit(fighter(50, 0), image.Pt(5, 5))
	left, b := fightNow(a, []*Unit{loner}, testEnemies(30, around(image.Pt(5, 5), 3)...))
	if len(left) != 0 || len(b.fought) != 3 || b.rounds != 1 || b.unrecruited.damage != 0 {
		t.Fatalf("got %d enemies left after %d fights in %d rounds", len(left), len(b.fought), b.rounds)
	}
}

func TestBattle_EnemyHitsBackAtTheWeakestInReach(t *testing.T) {
	a := adventurerOn(image.Pt(5, 5))
	near, weak, far := NewUnit(testEntity, image.Pt(5, 5)), NewUnit(testEntity, image.Pt(5, 5)), NewUnit(testEntity, image.Pt(9, 9))
	a.Health, near.Health, weak.Health, far.Health = 100, 60, 50, 10
	for _, u := range []*Unit{near, weak, far} {
		u.leader = a
	}
	weak.Armor = 2
	enemies := testEnemies(1, image.Pt(6, 5))
	enemies[0].Strength = 22

	// It falls in this fight, but the hits land at the same time.
	left, b := fightNow(a, []*Unit{near, weak, far}, enemies)
	if len(left) != 0 || a.hurt != 0 || near.hurt != 0 || far.hurt != 0 || weak.hurt != 20 {
		t.Errorf("lost health: adventurer %d, near %d, far %d, weak %d; want 20 for the weak one", a.hurt, near.hurt, far.hurt, weak.hurt)
	}
	if b.enemies.damage != 20 {
		t.Errorf("enemies did %d damage, want 20", b.enemies.damage)
	}
}

func TestBattle_FallenDontFightInTheNextRound(t *testing.T) {
	a := adventurerOn(image.Pt(5, 5))
	a.Entity.Stats = fighter(10, 0).Stats
	a.Health = 3
	_, b := fightNow(a, nil, testEnemies(100, around(image.Pt(5, 5), 4)...))
	if a.healthLeft() != 0 || len(b.fought) != 3 {
		t.Fatalf("adventurer has %d health left after %d fights, want none after 3", a.healthLeft(), len(b.fought))
	}
}

func TestTurn_FallenUnitsLeaveTheMap(t *testing.T) {
	g := newTestGame(t)
	u := g.units[0]
	u.x, u.y = unitPosition(g.enemies[0].on.Add(image.Pt(1, 0)))
	u.from = g.enemies[0].on.Add(image.Pt(1, 0))
	u.to, u.Health, u.leader = u.from, 1, g.player
	g.player.army = Army{units: []*Unit{u}, command: CommandStop}
	units, members := len(g.units), len(g.crowd.members)

	playUntil(t, g, PhaseSecond)
	if len(g.units) != units-1 || len(g.crowd.members) != members-1 || len(g.player.army.units) != 0 {
		t.Fatalf("got %d units, %d members and %d in the army", len(g.units), len(g.crowd.members), len(g.player.army.units))
	}
	if g.mode == ModeDefeat {
		t.Error("lost the level with the adventurer still standing")
	}
}

func TestTurn_RetryAfterTheAdventurerFalls(t *testing.T) {
	g := newTestGame(t)
	level := g.levels.current
	g.player.x, g.player.y = unitPosition(g.enemies[0].on.Add(image.Pt(1, 0)))
	g.player.hurt = g.player.Health - 1
	playUntil(t, g, PhaseSecond)
	if g.mode != ModeDefeat {
		t.Fatal("the adventurer fell, but the level goes on")
	}

	g.retry()
	if g.mode != ModeGame || g.levels.current != level || g.player.hurt != 0 ||
		g.phases != (PhaseLoop{}) || !slices.Contains(g.crowd.members, occupant(g.player)) {
		t.Fatal("the level didn't start over with a healthy adventurer")
	}
}

func TestBattle_Title(t *testing.T) {
	for _, tt := range []struct {
		fights, rounds int
		want           string
	}{
		{0, 0, "Turn 12: no fights"},
		{1, 1, "Turn 12: 1 fight"},
		{3, 1, "Turn 12: 3 fights at once"},
		{4, 2, "Turn 12: 4 fights in 2 rounds"},
	} {
		b := battle{turn: 12, fought: make([]*fight, tt.fights), rounds: tt.rounds}
		if got := strings.TrimSpace(b.lines()[0]); got != tt.want {
			t.Errorf("got %q, want %q", got, tt.want)
		}
	}
}

func TestTurn_FindsFightsAtTheEndOfMain(t *testing.T) {
	g := newTestGame(t)
	for turn := 1; turn <= 3; turn++ {
		playUntil(t, g, PhaseMain)
		if g.phases.number() != turn {
			t.Fatalf("got turn %d, want %d", g.phases.number(), turn)
		}
		// Getting next to an enemy during the main phase is early enough.
		g.playTick(Orders{})
		g.player.x, g.player.y = unitPosition(g.enemies[0].on.Add(image.Pt(1, 0)))
		playUntil(t, g, PhaseCombat)
		if g.battle == nil || g.battle.turn != turn || len(g.battle.waiting) == 0 || len(g.battle.fought) != 0 {
			t.Fatalf("turn %d: got battle %+v before combat", turn, g.battle)
		}
		g.enemies[0].hurt = 0
		playUntil(t, g, PhaseStart)
	}
	g.startLevel()
	if g.phases.number() != 1 || g.battle != nil {
		t.Errorf("new map starts in turn %d with battle %v", g.phases.number(), g.battle)
	}
}
