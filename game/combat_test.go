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

func TestDamage(t *testing.T) {
	attacker := Stats{Strength: 5, Attack: 4}
	for _, tt := range []struct{ armor, defense, want int }{{0, 0, 9}, {2, 3, 4}, {5, 4, 1}, {50, 50, 1}} {
		if got := damage(attacker, Stats{Armor: tt.armor, Defense: tt.defense}); got != tt.want {
			t.Errorf("armor %d, defense %d: got %d, want %d", tt.armor, tt.defense, got, tt.want)
		}
	}
}

func TestFight_OnlyAdjacentTiles(t *testing.T) {
	middle := image.Pt(5, 5)
	a := adventurerOn(middle)
	a.Entity.Stats = fighter(2, 1).Stats
	for x := 3; x <= 7; x++ {
		for y := 3; y <= 7; y++ {
			p := image.Pt(x, y)
			enemies := testEnemies(10, p)
			fight(a, nil, enemies)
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

	enemies, _ := fight(a, []*Unit{left, right, loner}, testEnemies(5000, image.Pt(6, 5)))
	if len(enemies) != 1 || enemies[0].hurt != 1111 {
		t.Fatalf("enemy lost %d, want 1111", enemies[0].hurt)
	}
}

func TestFight_HitsWeakestAndMovesOn(t *testing.T) {
	a := adventurerOn(image.Pt(5, 5))
	a.Entity.Stats = fighter(10, 0).Stats
	units := []*Unit{NewUnit(fighter(10, 0), image.Pt(5, 5))}
	enemies := testEnemies(30, image.Pt(4, 5), image.Pt(6, 5))
	enemies[1].hurt = 20

	// The first hit defeats the weaker one, so the second goes to the other.
	left, _ := fight(a, units, enemies)
	if len(left) != 1 || left[0] != enemies[0] || left[0].hurt != 10 {
		t.Fatalf("got %d enemies left, the first lost %d", len(left), enemies[0].hurt)
	}
}

func TestTurn_FightsOncePerCombatPhase(t *testing.T) {
	g := newTestGame(t)
	e := g.enemies[0]
	g.player.x, g.player.y = unitPosition(e.on.Add(image.Pt(1, 0)))
	hit := damage(g.player.Stats, e.Stats)
	members := len(g.crowd.members)

	playUntil(t, g, PhaseCombat)
	if e.hurt != 0 {
		t.Fatal("enemy was hurt before combat")
	}
	playUntil(t, g, PhaseSecond)
	if e.hurt != hit {
		t.Fatalf("enemy lost %d, want one hit of %d", e.hurt, hit)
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
	if a.tile() != image.Pt(4, 5) || a.waiting {
		t.Fatalf("adventurer is on %v, waiting=%v", a.tile(), a.waiting)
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
	for name, enemies := range map[string][]image.Point{
		"off the map":      {{X: -1, Y: 0}},
		"in a wall":        {{X: 3, Y: 3}},
		"on a start point": {{X: 0, Y: 0}},
		"same tile twice":  {{X: 1, Y: 1}, {X: 1, Y: 1}},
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
