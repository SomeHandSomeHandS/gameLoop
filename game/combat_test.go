package game

import (
	"image"
	"path/filepath"
	"testing"
)

func fighter(strength, attack int) Entity {
	e := testEntity
	e.Strength, e.Attack = strength, attack
	return e
}

func testEnemies(health int, tiles ...image.Point) []*Enemy {
	e := testEntity
	e.Health = health
	return NewEnemies(e, tiles)
}

// highRoll gives everyone their best roll. An attack hits if attack is at least as high as
// the target's defense, and takes the strength minus the armor.
func highRoll(_, high int) int { return high }

// fightNow plays a whole battle with the best rolls, and returns the enemies that are left with its stats.
// The adventurer attacks as often as it can, at the same times and with the same opponents
// as a unit would.
func fightNow(a *Adventurer, units []*Unit, enemies []*Enemy) ([]*Enemy, *battle) {
	b := newBattle(1, highRoll, a, units, enemies)
	attack := likeUnit(b, a)
	for b.startRound() {
		for step := range combatSteps {
			land(append(attack(step), b.play(step)...))
		}
	}
	b.tally()
	return standing(enemies), b
}

// likeUnit returns the attacks that the adventurer makes in each step if it attacks when, and
// whom, a unit of its speed would.
func likeUnit(b *battle, a *Adventurer) func(step int) []strike {
	attacks, total := map[*fight]int{}, 0
	return func(step int) []strike {
		if !a.AttackSpeed.attacksIn(step) || total == a.AttackSpeed.attacks() || a.healthLeft() <= 0 {
			return nil
		}
		var in *fight
		var target ranked
		for _, f := range b.round {
			if f.side != &b.army || f.left(ranked{occupant: a}) || in != nil && attacks[f] >= attacks[in] {
				continue
			}
			if foe, ok := opponent(1, f.foes); ok {
				in, target = f, foe
			}
		}
		if in == nil {
			return nil
		}
		attacks[in]++
		total++
		return []strike{b.roll.strike(ranked{a, 1}, target, in.side)}
	}
}

// liveFight returns a function that plays one tick of a battle, first the rules and then what
// everyone shows.
func liveFight(b *battle, a *Adventurer, others ...occupant) func() {
	attack := likeUnit(b, a)
	b.startRound()
	tick := 0
	return func() {
		if step := tick / stepTicks; tick%stepTicks == 0 && step < combatSteps {
			land(append(attack(step), b.play(step)...))
		}
		tick++
		a.Animate()
		for _, m := range others {
			m.entity().Animate()
		}
	}
}

func TestFight_OnlyAdjacentTiles(t *testing.T) {
	middle := image.Pt(5, 5)
	a := adventurerOn(middle)
	a.Entity.Stats = fighter(3, 0).Stats
	a.Health = 100
	for x := 3; x <= 7; x++ {
		for y := 3; y <= 7; y++ {
			p := image.Pt(x, y)
			enemies := testEnemies(10, p)
			fightNow(a, nil, enemies)
			want := 0
			if p != middle && p.In(image.Rect(4, 4, 7, 7)) {
				want = 3
			}
			if enemies[0].hurt != want {
				t.Errorf("enemy at %v lost %d, want %d", p, enemies[0].hurt, want)
			}
		}
	}
}

func TestFight_EveryUnit(t *testing.T) {
	a := adventurerOn(image.Pt(5, 5))
	a.Entity.Stats = fighter(1, 0).Stats
	left, right := NewUnit(fighter(10, 0), image.Pt(7, 5)), NewUnit(fighter(100, 0), image.Pt(7, 5))
	a.Recruit([]*Unit{left, right})
	// This one is next to the enemy too, but in no army.
	loner := NewUnit(fighter(1000, 0), image.Pt(6, 4))

	enemies, _ := fightNow(a, []*Unit{left, right, loner}, testEnemies(5000, image.Pt(6, 5)))
	if len(enemies) != 1 || enemies[0].hurt != 1111 {
		t.Fatalf("enemy lost %d, want 1111", enemies[0].hurt)
	}
}

func TestTurn_FightsInEveryCombatPhase(t *testing.T) {
	g := newTestGame(t)
	// One enemy on each of two tiles, so that the tile is free once it has fallen.
	g.levels.current.Enemies = []image.Point{{X: 5, Y: 9}, {X: 10, Y: 8}}
	g.startLevel()
	e := g.enemies[0]
	// A unit that stays there does the fighting.
	u := g.units[0]
	u.from = e.on.Add(image.Pt(1, 0))
	u.to = u.from
	u.x, u.y = unitPosition(u.to)
	u.Health = 1000
	giveArmy(g.player, CommandStop, u)
	hit := u.AttackSpeed.attacks() * (u.Strength - e.Armor)
	e.Health = 3 * hit
	members := len(g.crowd.members)

	playUntil(t, g, PhaseCombat)
	if e.hurt != 0 {
		t.Fatal("enemy was hurt before combat")
	}
	playUntil(t, g, PhaseSecond)
	if e.hurt != hit {
		t.Fatalf("enemy lost %d, want %d", e.hurt, hit)
	}

	if !g.crowd.enemyOn(e.on) {
		t.Fatal("enemy doesn't hold its tile")
	}
	for range (e.Health - 1) / hit {
		playUntil(t, g, PhaseCombat)
		playUntil(t, g, PhaseSecond)
	}
	if len(g.enemies) != 1 || len(g.crowd.members) != members-1 || !g.player.fits(e.on) {
		t.Fatal("defeated enemy is still there")
	}
}

func TestEnemy_BlocksItsTile(t *testing.T) {
	level := testLevel([]image.Point{{X: 8, Y: 5}})
	enemy := image.Pt(5, 5)
	a, u := adventurerOn(image.Pt(4, 5)), NewUnit(testEntity, image.Pt(3, 5))
	NewCrowd(level.board, a, []*Unit{u}).addEnemies(testEnemies(1, enemy))
	for range 5 * ticksPerTile {
		a.Walk(DirRight, true)
	}
	if a.tile() != image.Pt(4, 5) {
		t.Fatalf("adventurer is on %v, want in front of the enemy", a.tile())
	}

	r := NewRoute(level)
	for range 20 * ticksPerTile {
		u.Update(r)
		if u.to == enemy {
			t.Fatal("unit walked onto the enemy")
		}
	}
	checkStandingOn(t, u, level.Ends[0])
}

func TestLoadLevel_InvalidEnemies(t *testing.T) {
	layer := filledLayer(tilesPerLayer, testFloor)
	layer[tileIndex(image.Pt(3, 3))] = testWall
	layer[tileIndex(image.Pt(4, 4))] = testGrass
	for name, enemies := range map[string][]image.Point{
		"off the map":      {{X: -1, Y: 0}},
		"in a wall":        {{X: 3, Y: 3}},
		"on a start point": {{X: 0, Y: 0}},
		"on grass":         {{X: 1, Y: 1}, {X: 4, Y: 4}},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeLevel(t, dir, "level.json", Level{
				Layers: [][]int{layer}, Starts: []image.Point{{}}, Ends: []image.Point{{X: 9, Y: 9}}, Enemies: enemies,
			})
			if _, err := loadLevel(filepath.Join(dir, "level.json"), testTiles); err == nil {
				t.Fatal("expected an error, got nil")
			}
		})
	}
}

func TestShippedLevels_EnemiesFollowTheTileRules(t *testing.T) {
	g := newGameOn(t, "simple layer")
	for {
		level := g.levels.current
		on := map[image.Point]int{}
		for _, e := range g.enemies {
			for _, p := range standingTiles(e) {
				if !level.board.SpritePath(p) {
					t.Errorf("%s: %s at %v is off the path", level.Name, e.Name, p)
				}
			}
			if !e.boss {
				on[e.on]++
			}
		}
		if len(on) == 0 {
			t.Errorf("%s: no enemies", level.Name)
		}
		for p, n := range on {
			if n != 3 {
				t.Errorf("%s: %d enemies on %v, want 3", level.Name, n, p)
			}
		}
		if len(g.levels.next) == 0 {
			return
		}
		g.nextLevel()
	}
}

func TestLevel_CheckRoom(t *testing.T) {
	p := image.Pt(5, 5)
	for _, tt := range []struct {
		name    string
		size    Size
		enemies int
		fits    bool
	}{
		{"three medium", SizeMedium, 3, true},
		{"four medium", SizeMedium, 4, false},
		{"two large", SizeLarge, 2, true},
		{"three large", SizeLarge, 3, false},
	} {
		level := testLevel([]image.Point{{X: 9, Y: 9}})
		for range tt.enemies {
			level.Enemies = append(level.Enemies, p)
		}
		if err := level.checkRoom(sized(tt.size), sized(SizeVeryLarge)); (err == nil) != tt.fits {
			t.Errorf("%s: got error %v, want fits %v", tt.name, err, tt.fits)
		}
	}
}

func TestEnemies_ShareATileInOneArmy(t *testing.T) {
	p := image.Pt(6, 5)
	enemies := testEnemies(1000, p, p, p)
	army := []*Unit{NewUnit(testEntity, image.Pt(5, 5)), NewUnit(testEntity, image.Pt(5, 5)), NewUnit(testEntity, image.Pt(5, 5))}
	a := adventurerOn(image.Pt(0, 0))
	giveArmy(a, CommandStop, army...)
	b := newBattle(1, highRoll, a, army, enemies)
	if len(b.waiting) != 1 || len(b.waiting[0].members) != 3 || len(b.waiting[0].foes) != 3 {
		t.Fatalf("got %d fights, want one of three against three", len(b.waiting))
	}
}
