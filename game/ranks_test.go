package game

import (
	"image"
	"slices"
	"testing"
)

// armyOn returns one unit with 100 health on each tile, whose hits do strength damage.
func armyOn(strength int, tiles ...image.Point) []*Unit {
	var units []*Unit
	for _, p := range tiles {
		u := NewUnit(fighter(strength, 0), p)
		u.Health = 100
		units = append(units, u)
	}
	return units
}

// standingColumn returns n tiles from the top down.
func standingColumn(x, y, n int) []image.Point {
	var tiles []image.Point
	for i := range n {
		tiles = append(tiles, image.Pt(x, y+i))
	}
	return tiles
}

func hurts[T occupant](members []T) []int {
	var hurt []int
	for _, m := range members {
		hurt = append(hurt, m.entity().hurt)
	}
	return hurt
}

func TestOpponent(t *testing.T) {
	enemies := testEnemies(10, standingColumn(0, 0, 5)...)
	ranks := rank(enemies)
	for _, tt := range []struct {
		name           string
		position, want int
		fallen         []int
	}{
		{"same position", 2, 2, nil},
		{"outnumbered", 9, 5, nil},
		{"closest one below", 5, 4, []int{5}},
		{"closest one above", 1, 3, []int{1, 2}},
		{"tie goes to the lower one", 3, 2, []int{3}},
		{"nobody left", 3, 0, []int{1, 2, 3, 4, 5}},
	} {
		for i, e := range enemies {
			e.hurt = 0
			if slices.Contains(tt.fallen, i+1) {
				e.hurt = 10
			}
		}
		got, ok := opponent(tt.position, ranks)
		if ok != (tt.want > 0) || got.position != tt.want {
			t.Errorf("%s: position %d doesn't hit %d", tt.name, tt.position, tt.want)
		}
	}
}

// Each army stands in a column, side by side with the other one.
func TestFight_DamageByPosition(t *testing.T) {
	for _, tt := range []struct {
		units, enemies         int
		unitsHurt, enemiesHurt []int
	}{
		{3, 3, []int{7, 7, 7}, []int{10, 10, 10}},
		// The fifth unit is two tiles from the closest enemy, so it sits out.
		{5, 3, []int{7, 7, 7, 0, 0}, []int{10, 10, 20}},
		// So does the fourth enemy here.
		{2, 4, []int{7, 14}, []int{10, 10, 0, 0}},
	} {
		units := armyOn(10, standingColumn(5, 5, tt.units)...)
		enemies := testEnemies(100, standingColumn(6, 5, tt.enemies)...)
		for _, e := range enemies {
			e.Strength = 7
		}
		_, b := fightNow(adventurerOn(image.Pt(0, 0)), units, enemies)
		if len(b.fought) != 1 {
			t.Errorf("%d against %d counts as %d fights, want 1", tt.units, tt.enemies, len(b.fought))
		}
		if got := hurts(units); !slices.Equal(got, tt.unitsHurt) {
			t.Errorf("%d against %d: units lost %v, want %v", tt.units, tt.enemies, got, tt.unitsHurt)
		}
		if got := hurts(enemies); !slices.Equal(got, tt.enemiesHurt) {
			t.Errorf("%d against %d: enemies lost %v, want %v", tt.units, tt.enemies, got, tt.enemiesHurt)
		}
	}
}

func TestFight_OnlyThoseNextToTheEnemyTakePart(t *testing.T) {
	// The adventurer and the first unit in line didn't make it to the enemies, but the
	// second one did. The third enemy is too far back.
	a := adventurerOn(image.Pt(3, 5))
	a.Entity.Stats = fighter(1, 0).Stats
	a.Health = 100
	units := armyOn(10, image.Pt(3, 6), image.Pt(5, 5))
	giveArmy(a, CommandFollowBehind, units...)
	enemies := testEnemies(100, image.Pt(6, 5), image.Pt(6, 6), image.Pt(7, 6))
	for _, e := range enemies {
		e.Strength = 7
	}
	fightNow(a, units, enemies)
	// It has position 2 in its army, as the adventurer isn't in the fight, so it hits the second.
	if got := hurts(enemies); !slices.Equal(got, []int{0, 10, 0}) {
		t.Errorf("enemies lost %v, want 10 for the second", got)
	}
	if got := hurts(units); a.hurt != 0 || !slices.Equal(got, []int{0, 14}) {
		t.Errorf("adventurer lost %d and units %v, want 14 for the second unit only", a.hurt, got)
	}
}

func TestAdventurer_RanksMoveUp(t *testing.T) {
	a := adventurerOn(image.Pt(5, 5))
	units := armyOn(1, image.Pt(5, 5), image.Pt(5, 5), image.Pt(5, 5))
	a.Recruit(units)
	check := func(want ...*Entity) {
		t.Helper()
		ranks := a.ranks()
		if len(ranks) != len(want) {
			t.Fatalf("got %d in the army, want %d", len(ranks), len(want))
		}
		for i, r := range ranks {
			if r.position != i+1 || r.entity() != want[i] {
				t.Errorf("wrong one in position %d", i+1)
			}
		}
	}
	check(&a.Entity, &units[0].Entity, &units[1].Entity, &units[2].Entity)
	a.removeUnits(func(u *Unit) bool { return u == units[1] })
	check(&a.Entity, &units[0].Entity, &units[2].Entity)
}

// Side by side with the enemies, the units match their positions one by one.
func TestFight_AdventurerTakesPositionOneOnlyInTheFight(t *testing.T) {
	for _, tt := range []struct {
		name  string
		hero  image.Point
		hurt  []int
		spent int
	}{
		{"away", image.Pt(1, 1), []int{7, 7, 7}, 0},
		{"next to them", image.Pt(6, 4), []int{7, 7, 0}, 7},
	} {
		a := adventurerOn(tt.hero)
		a.Entity.Stats = fighter(1, 0).Stats
		a.Health = 100
		units := armyOn(10, standingColumn(5, 5, 3)...)
		giveArmy(a, CommandFollowBehind, units...)
		enemies := testEnemies(100, standingColumn(6, 5, 3)...)
		for _, e := range enemies {
			e.Strength = 7
		}
		fightNow(a, units, enemies)
		if got := hurts(units); !slices.Equal(got, tt.hurt) || a.hurt != tt.spent {
			t.Errorf("%s: units lost %v and the adventurer %d, want %v and %d", tt.name, got, a.hurt, tt.hurt, tt.spent)
		}
	}
}

func TestEnemyArmies(t *testing.T) {
	enemies := testEnemies(1, image.Pt(1, 1), image.Pt(9, 9), image.Pt(3, 1), image.Pt(2, 2))
	boss := NewBoss(testEntity, image.Pt(4, 1))
	armies := enemyArmies(append(enemies, boss))
	want := [][]*Enemy{{boss}, {enemies[0], enemies[2], enemies[3]}, {enemies[1]}}
	if len(armies) != len(want) {
		t.Fatalf("got %d armies, want %d", len(armies), len(want))
	}
	for i, army := range armies {
		if len(army) != len(want[i]) {
			t.Fatalf("army %d has %d enemies, want %d", i, len(army), len(want[i]))
		}
		for j, r := range army {
			if r.position != j+1 || r.entity() != &want[i][j].Entity {
				t.Errorf("army %d: wrong one in position %d", i, j+1)
			}
		}
	}
}
