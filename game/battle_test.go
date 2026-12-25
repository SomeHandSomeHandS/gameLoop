package game

import (
	"image"
	"strings"
	"testing"
)

func TestFight_BattleStats(t *testing.T) {
	a := adventurerOn(image.Pt(5, 5))
	a.Entity.Stats = fighter(10, 0).Stats
	a.Name, a.Health = "Hero", 100
	member, far, loner := NewUnit(fighter(5, 0), image.Pt(7, 5)), NewUnit(fighter(5, 0), image.Pt(7, 5)), NewUnit(fighter(3, 0), image.Pt(6, 4))
	for _, u := range []*Unit{member, far, loner} {
		u.Health = 50
	}
	a.Recruit([]*Unit{member, far})
	far.from, far.to = image.Pt(12, 12), image.Pt(12, 12)
	far.x, far.y = unitPosition(far.to)
	member.hurt = 20

	boss := NewBoss(testEntity, image.Pt(5, 6))
	boss.Name, boss.Health = "Red Knight", 50
	other := testEnemies(30, image.Pt(0, 0))[0]
	_, b := fightNow(a, []*Unit{member, far, loner}, []*Enemy{boss, other})

	// The boss hits the member back for 1. The far unit is in the army's health, but too
	// far away to take part.
	for _, tt := range []struct{ got, want side }{
		{b.army, side{name: "Hero's army", members: 3, strikes: 2, hits: 2, damage: 15, health: 179, fullHealth: 200}},
		{b.unrecruited, side{name: "Unrecruited", members: 1, health: 50, fullHealth: 50}},
		{b.boss, side{name: "Red Knight", members: 1, strikes: 1, hits: 1, damage: 1, health: 35, fullHealth: 50}},
		{b.enemies, side{name: "Enemies", members: 1, health: 30, fullHealth: 30}},
	} {
		if tt.got != tt.want {
			t.Errorf("got %+v, want %+v", tt.got, tt.want)
		}
	}
}

func TestFight_DamageStopsAtHealthLeft(t *testing.T) {
	a := adventurerOn(image.Pt(5, 5))
	a.Entity.Stats = fighter(20, 0).Stats
	loner := NewUnit(fighter(20, 0), image.Pt(5, 5))
	left, b := fightNow(a, []*Unit{loner}, testEnemies(30, image.Pt(6, 5)))
	if len(left) != 0 || b.army.damage != 20 || b.unrecruited.damage != 10 || b.enemies.health != 0 {
		t.Fatalf("got %d enemies left and %+v", len(left), b)
	}
}

func TestBattle_LinesFitAndSkipEmptySides(t *testing.T) {
	a := adventurerOn(image.Pt(5, 5))
	a.Name, a.Health = "A very long name", 10000
	boss := NewBoss(testEntity, image.Pt(10, 10))
	boss.Name, boss.Health, boss.hurt = "Red Knight", 50, 36
	b := newBattle(1, highRoll, a, nil, []*Enemy{boss})
	b.army.damage = 10000
	lines := b.lines()
	if len(lines) != 4 || !strings.Contains(lines[3], "Red Knight") || !strings.Contains(lines[3], "14/50") {
		t.Fatalf("got lines %q", lines)
	}
	for _, line := range lines {
		if len(line) != len(lines[0]) {
			t.Errorf("%q is out of line", line)
		}
	}
}

func TestTurn_BattleStatsMatchTheBoss(t *testing.T) {
	g := newBossGame(t)
	if g.boss.Name != "Red Knight" || g.boss.Health != 50 {
		t.Fatalf("boss is %q with %d health", g.boss.Name, g.boss.Health)
	}
	foesLeft := func() int {
		left := 0
		for _, e := range g.enemies {
			left += e.healthLeft()
		}
		return left
	}
	for g.boss.healthLeft() > 0 {
		if g.phases.turn > 50 {
			t.Fatal("boss is still standing after 50 turns")
		}
		before := foesLeft()
		playUntil(t, g, PhaseCombat)
		hurtBefore := g.player.hurt
		for _, u := range g.units {
			hurtBefore += u.hurt
		}
		playUntil(t, g, PhaseSecond)
		b := g.battle
		b.tally()
		if b.boss.health != g.boss.healthLeft() || b.army.damage+b.unrecruited.damage != before-foesLeft() ||
			b.boss.damage+b.enemies.damage != b.army.fullHealth-b.army.health+b.unrecruited.fullHealth-b.unrecruited.health-hurtBefore {
			t.Fatalf("enemies went from %d to %d, but the stats are %+v", before, foesLeft(), b)
		}
		t.Logf("turn %d: red knight has %d left and his guards %d", g.phases.turn+1, b.boss.health, b.enemies.health)
		playUntil(t, g, PhaseStart)
	}
	// With no enemy left, there is no battle.
	playUntil(t, g, PhaseSecond)
	if g.battle != nil {
		t.Errorf("got stats %+v without a battle", g.battle)
	}
}
