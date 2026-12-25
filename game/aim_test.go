package game

import (
	"image"
	"slices"
	"testing"
)

// middleOf returns the middle of an entity's body on the screen.
func middleOf(m occupant) image.Point {
	b := m.entity().body()
	return b.Min.Add(b.Max).Div(2)
}

// skirmishGame returns a game with only the adventurer, on 5, 5, and enemies on these tiles.
// The adventurer takes 10 with every attack.
func skirmishGame(t *testing.T, health int, tiles ...image.Point) *Game {
	g := newTestGame(t)
	g.units, g.boss = nil, nil
	g.enemies = testEnemies(health, tiles...)
	g.crowd = NewCrowd(g.levels.current.board, g.player, nil)
	g.crowd.addEnemies(g.enemies)
	g.player.Stats = fighter(10, 0).Stats
	g.player.Health, g.player.AttackSpeed = 1000, AttackNormal
	g.player.x, g.player.y = unitPosition(image.Pt(5, 5))
	return g
}

func clickOn(m occupant) Orders {
	return Orders{attacking: true, target: middleOf(m)}
}

func TestClick_HitsTheClosestEnemy(t *testing.T) {
	// Three in a row above the adventurer.
	tiles := []image.Point{{X: 4, Y: 4}, {X: 5, Y: 4}, {X: 6, Y: 4}}
	left := image.Pt(4*tileSize+tileSize/2, 4*tileSize+tileSize/2)
	for name, tt := range map[string]struct {
		click image.Point
		want  []int
	}{
		"first":             {left, []int{10, 0, 0}},
		"second":            {left.Add(image.Pt(tileSize, 0)), []int{0, 10, 0}},
		"third":             {left.Add(image.Pt(2*tileSize, 0)), []int{0, 0, 10}},
		"beside the third":  {left.Add(image.Pt(3*tileSize, 0)), []int{0, 0, 10}},
		"on the adventurer": {left.Add(image.Pt(tileSize, tileSize)), []int{0, 10, 0}},
		"too far right":     {left.Add(image.Pt(4*tileSize, 0)), []int{0, 0, 0}},
		"behind the player": {left.Add(image.Pt(tileSize, 2*tileSize)), []int{0, 0, 0}},
		"far away":          {image.Pt(200, 200), []int{0, 0, 0}},
	} {
		t.Run(name, func(t *testing.T) {
			g := skirmishGame(t, 100, tiles...)
			g.playTick(Orders{attacking: true, target: tt.click})
			if got := hurts(g.enemies); !slices.Equal(got, tt.want) {
				t.Errorf("enemies lost %v, want %v", got, tt.want)
			}
			valid := !slices.Equal(tt.want, []int{0, 0, 0})
			if started := len(g.skirmishes) == 1; started != valid {
				t.Errorf("skirmish started is %v, want %v", started, valid)
			}
			// All three fight back, for 1 each.
			if fought := g.player.hurt == 3; fought != valid || !fought && g.player.hurt != 0 {
				t.Errorf("adventurer lost %d", g.player.hurt)
			}
			if ready := g.player.recovery == 0; ready == valid {
				t.Errorf("adventurer can attack again is %v", ready)
			}
		})
	}
}

func TestClick_TieGoesToTheLowerPosition(t *testing.T) {
	// The first two are next to the one in between, which has fallen, and so in one army.
	for name, tiles := range map[string][]image.Point{
		"left first":  {{X: 4, Y: 4}, {X: 6, Y: 4}, {X: 5, Y: 4}},
		"right first": {{X: 6, Y: 4}, {X: 4, Y: 4}, {X: 5, Y: 4}},
	} {
		a, enemies := adventurerOn(image.Pt(5, 5)), testEnemies(100, tiles...)
		a.Health = 100
		enemies[2].hurt = 100
		// The body reaches one pixel further on one side, so the middle is found by trying.
		ties := 0
		for x := range screenWidth {
			click := image.Pt(x, middleOf(enemies[0]).Y)
			p, q := aimAt(ranked{enemies[0], 1}, click), aimAt(ranked{enemies[1], 2}, click)
			if p.outside != q.outside || p.middle != q.middle {
				continue
			}
			ties++
			if foe, ok := aimedAt(click, a, enemies); !ok || foe.position != 1 {
				t.Errorf("%s: a click in the middle hits position %d, want 1", name, foe.position)
			}
		}
		if ties == 0 {
			t.Errorf("%s: no pixel is equally close to both", name)
		}
	}
}

func TestClick_OnlyNextToTheAdventurer(t *testing.T) {
	// The second enemy is in the same army, but two tiles from the adventurer.
	g := skirmishGame(t, 100, image.Pt(6, 5), image.Pt(7, 5), image.Pt(5, 9))
	g.playTick(clickOn(g.enemies[2]))
	if g.player.recovery != 0 || g.enemies[2].hurt != 0 {
		t.Error("a click on an enemy far away counted as an attack")
	}
	// This click is next to the first one, and hits that one, though the second is closer.
	g.playTick(clickOn(g.enemies[1]))
	if got := hurts(g.enemies); !slices.Equal(got, []int{10, 0, 0}) {
		t.Errorf("enemies lost %v, want only the one next to the adventurer hit", got)
	}
	// Only that one is close enough to fight back.
	if g.player.hurt != 1 {
		t.Errorf("adventurer lost %d, want 1", g.player.hurt)
	}
}

func TestClick_BossByHisHead(t *testing.T) {
	// He is twice as tall as others, so his head is well above his tiles.
	boss := NewBoss(testEntity, image.Pt(5, 4))
	a := adventurerOn(image.Pt(5, 5))
	click := image.Pt(middleOf(boss).X, boss.body().Min.Y+2)
	if _, ok := aimedAt(click, a, []*Enemy{boss}); !ok {
		t.Error("a click on the boss's head missed him")
	}
}

func TestClick_AttacksInEveryPhase(t *testing.T) {
	g := skirmishGame(t, 1000, image.Pt(6, 5))
	for p := PhaseStart; p <= PhaseEnd; p++ {
		playUntil(t, g, p)
		g.player.recovery = 0
		before := g.enemies[0].hurt
		g.playTick(clickOn(g.enemies[0]))
		if g.enemies[0].hurt != before+10 {
			t.Errorf("%v: enemy lost %d, want 10", p, g.enemies[0].hurt-before)
		}
		if got, want := len(g.skirmishes) > 0, p != PhaseCombat; got != want {
			t.Errorf("%v: skirmish is %v, want %v", p, got, want)
		}
	}
}

func TestClick_NoFasterThanTheAttackSpeed(t *testing.T) {
	for _, speed := range []AttackSpeed{AttackSlow, AttackNormal, AttackFast} {
		t.Run(speed.String(), func(t *testing.T) {
			g := skirmishGame(t, 1000, image.Pt(6, 5))
			g.player.AttackSpeed = speed
			playUntil(t, g, PhaseStandby)
			var at []int
			for tick := range phases[PhaseStandby].ticks {
				before := g.enemies[0].hurt
				g.playTick(clickOn(g.enemies[0]))
				if g.enemies[0].hurt > before {
					at = append(at, tick)
				}
			}
			pause := combatSteps * stepTicks / speed.attacks()
			for i, tick := range at {
				if tick != i*pause {
					t.Errorf("%v: attacks in ticks %v, want %d apart", speed, at, pause)
					break
				}
			}
			if want := (phases[PhaseStandby].ticks + pause - 1) / pause; len(at) != want {
				t.Errorf("%v: %d attacks, want %d", speed, len(at), want)
			}
		})
	}
}

func TestClick_LimitedInTheCombatPhase(t *testing.T) {
	g := skirmishGame(t, 1000, image.Pt(6, 5))
	playUntil(t, g, PhaseCombat)
	for g.phases.current == PhaseCombat {
		g.playTick(clickOn(g.enemies[0]))
	}
	if got, want := g.battle.army.strikes, AttackNormal.attacks(); got != want {
		t.Errorf("attacked %d times, want %d", got, want)
	}
}

func TestClick_WaitsForTheLastAttack(t *testing.T) {
	g := skirmishGame(t, 100, image.Pt(6, 4), image.Pt(6, 6))
	g.playTick(clickOn(g.enemies[0]))
	g.playTick(clickOn(g.enemies[1]))
	if got := hurts(g.enemies); !slices.Equal(got, []int{10, 0}) {
		t.Fatalf("enemies lost %v right away", got)
	}
	for range AttackNormal.pause() {
		g.playTick(Orders{})
	}
	if got := hurts(g.enemies); !slices.Equal(got, []int{10, 10}) {
		t.Errorf("enemies lost %v, want 10 each", got)
	}
}

func TestSkirmish_NobodyAttacksWithoutAClick(t *testing.T) {
	g := skirmishGame(t, 100, image.Pt(6, 5))
	for g.phases.current != PhaseCombat {
		g.playTick(Orders{})
	}
	if g.player.hurt != 0 || g.enemies[0].hurt != 0 {
		t.Error("someone attacked before the combat phase")
	}
	playUntil(t, g, PhaseSecond)
	if g.player.hurt == 0 || g.enemies[0].hurt != 0 {
		t.Errorf("adventurer lost %d and the enemy %d, want only the enemy to attack", g.player.hurt, g.enemies[0].hurt)
	}
}

func TestSkirmish_LastsUntilTheAdventurerLeaves(t *testing.T) {
	g := skirmishGame(t, 100, image.Pt(6, 5))
	playUntil(t, g, PhaseStandby)
	g.playTick(clickOn(g.enemies[0]))
	for range 100 {
		g.playTick(Orders{})
	}
	// The enemy attacks at its own speed, every 192 ticks.
	if g.player.hurt != 1 || len(g.skirmishes) != 1 {
		t.Fatalf("adventurer lost %d in %d skirmishes, want 1 in 1", g.player.hurt, len(g.skirmishes))
	}
	for g.player.tile().X > 4 {
		g.playTick(Orders{dir: DirLeft, walking: true})
	}
	if len(g.skirmishes) != 0 {
		t.Error("the skirmish goes on without the adventurer")
	}
}

func TestSkirmish_UnitsStayOut(t *testing.T) {
	g := skirmishGame(t, 1000, image.Pt(6, 5))
	g.units = armyOn(10, image.Pt(5, 5), image.Pt(5, 4))
	g.units[0].leader = g.player
	g.player.army = Army{units: g.units[:1], command: CommandStop}
	for _, u := range g.units {
		g.crowd.addUnit(u)
	}
	playUntil(t, g, PhaseStandby)
	g.playTick(clickOn(g.enemies[0]))
	for g.phases.current == PhaseStandby {
		g.playTick(Orders{})
	}
	if g.enemies[0].hurt != 10 || g.units[0].hurt+g.units[1].hurt != 0 {
		t.Errorf("enemy lost %d and the units %v, want 10 and nothing", g.enemies[0].hurt, hurts(g.units))
	}
}

func TestSkirmish_FallenLeaveOnceTheyAreDown(t *testing.T) {
	g := skirmishGame(t, 10, image.Pt(6, 5))
	playUntil(t, g, PhaseStandby)
	g.playTick(clickOn(g.enemies[0]))
	ticks := 0
	for len(g.enemies) > 0 {
		if g.phases.current != PhaseStandby {
			t.Fatal("the fallen enemy never left")
		}
		g.playTick(Orders{})
		ticks++
	}
	if want := attackTicks + fallAnimation.ticks(); ticks < want-1 || ticks > want {
		t.Errorf("the fallen enemy left after %d ticks, want %d", ticks, want)
	}
	if g.crowd.enemyOn(image.Pt(6, 5)) {
		t.Error("the fallen enemy still holds its tile")
	}
}

func TestSkirmish_AdventurerCanFall(t *testing.T) {
	g := skirmishGame(t, 100, image.Pt(6, 5))
	g.player.Health = 1
	g.playTick(clickOn(g.enemies[0]))
	if g.player.healthLeft() != 0 || g.enemies[0].hurt != 10 {
		t.Fatal("want both attacks to land")
	}
	x := g.player.x
	for range 100 {
		o := clickOn(g.enemies[0])
		o.dir, o.walking = DirLeft, true
		g.playTick(o)
	}
	if g.mode != ModeDefeat || g.player.x != x || g.enemies[0].hurt != 10 {
		t.Error("want the level lost, without any more moves by the adventurer")
	}
}

func TestBattle_AdventurerWalksAway(t *testing.T) {
	g := skirmishGame(t, 100, image.Pt(6, 5))
	g.enemies[0].AttackSpeed = AttackFast
	unit := armyOn(1, image.Pt(7, 5))[0]
	unit.leader = g.player
	g.units = []*Unit{unit}
	g.crowd.addUnit(unit)
	g.player.army = Army{units: g.units, command: CommandStop}
	playUntil(t, g, PhaseCombat)
	g.playTick(Orders{})
	if g.player.hurt != 1 || unit.hurt != 0 {
		t.Fatalf("adventurer lost %d and the unit %d, want 1 and 0", g.player.hurt, unit.hurt)
	}
	for g.phases.current == PhaseCombat {
		g.playTick(Orders{dir: DirLeft, walking: true})
	}
	// The other five attacks go to the unit.
	if g.player.hurt != 1 || unit.hurt != 5 {
		t.Errorf("adventurer lost %d and the unit %d, want 1 and 5", g.player.hurt, unit.hurt)
	}
}

func TestBattle_AdventurerJoinsLate(t *testing.T) {
	g := skirmishGame(t, 100, image.Pt(6, 5))
	unit := armyOn(1, image.Pt(7, 5))[0]
	g.units = []*Unit{unit}
	unit.leader = g.player
	g.crowd.addUnit(unit)
	g.player.army = Army{units: g.units, command: CommandStop}
	g.player.x, g.player.y = unitPosition(image.Pt(3, 5))
	playUntil(t, g, PhaseCombat)
	for g.player.tile().X < 5 {
		g.playTick(Orders{dir: DirRight, walking: true})
	}
	g.playTick(clickOn(g.enemies[0]))
	b := g.battle
	b.tally()
	if len(g.skirmishes) != 0 || len(b.round[0].members) != 2 || b.army.strikes != 2 || g.enemies[0].hurt != 11 {
		t.Errorf("got %d in the fight, %d skirmishes and stats %+v", len(b.round[0].members), len(g.skirmishes), b.army)
	}
}

func TestTurn_EachRoundOfFightsGetsAllSteps(t *testing.T) {
	g := skirmishGame(t, 1000)
	g.enemies = loneEnemies(1000, around(image.Pt(5, 5), 4)...)
	g.crowd.addEnemies(g.enemies)
	playUntil(t, g, PhaseCombat)
	ticks := 0
	for g.phases.current == PhaseCombat {
		g.playTick(Orders{})
		ticks++
	}
	if want := phases[PhaseCombat].ticks + combatSteps*stepTicks; ticks != want {
		t.Errorf("two rounds took %d ticks, want %d", ticks, want)
	}
	if g.battle.rounds != 2 || g.battle.boss.strikes != 4 {
		t.Errorf("got %d rounds with %d attacks, want 2 with 4", g.battle.rounds, g.battle.boss.strikes)
	}
}
