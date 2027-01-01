package game

import (
	"image"
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestAttackSpeed_Attacks(t *testing.T) {
	for name, want := range map[string]int{"fast": 12, "normal": 8, "slow": 4} {
		var speed AttackSpeed
		if err := speed.UnmarshalText([]byte(name)); err != nil {
			t.Fatal(err)
		}
		a := adventurerOn(image.Pt(5, 5))
		a.Entity.Stats = fighter(10, 0).Stats
		a.Health, a.AttackSpeed = 100, speed
		enemy := testEnemies(1000, image.Pt(6, 5))[0]
		_, b := fightNow(a, nil, []*Enemy{enemy})
		if speed.String() != name || b.army.strikes != want || enemy.hurt != 10*want {
			t.Errorf("%s: %d attacks took %d, want %d attacks", name, b.army.strikes, enemy.hurt, want)
		}
	}
}

// rolls returns a roller with the given result for each highest roll. It fails if a roll
// doesn't start at low.
func rolls(t *testing.T, low map[int]int, results map[int]int) roller {
	return func(from, high int) int {
		if from != low[high] {
			t.Errorf("roll up to %d starts at %d, want %d", high, from, low[high])
		}
		return results[high]
	}
}

func TestAttackSpeed_SpreadOverCombat(t *testing.T) {
	for speed, want := range map[AttackSpeed][]int{
		AttackSlow:   {0, 12, 24, 36},
		AttackNormal: {0, 6, 12, 18, 24, 30, 36, 42},
		AttackFast:   {0, 4, 8, 12, 16, 20, 24, 28, 32, 36, 40, 44},
	} {
		var steps []int
		for step := range combatSteps {
			if speed.attacksIn(step) {
				steps = append(steps, step)
			}
		}
		if !slices.Equal(steps, want) {
			t.Errorf("%v attacks in steps %v, want %v", speed, steps, want)
		}
	}
}

func TestFight_FasterOnesGetMoreAttacksInBeforeAFall(t *testing.T) {
	// The unit's third attack is in step 8, before the enemy's second one in step 12.
	unit := armyOn(10, image.Pt(5, 5))[0]
	enemy := testEnemies(30, image.Pt(6, 5))[0]
	unit.AttackSpeed, enemy.AttackSpeed = AttackFast, AttackSlow
	_, b := fightNow(adventurerOn(image.Pt(0, 0)), []*Unit{unit}, []*Enemy{enemy})
	if b.unrecruited.strikes != 3 || b.enemies.strikes != 1 || enemy.healthLeft() != 0 {
		t.Errorf("unit attacked %d times and the enemy %d, want 3 and 1", b.unrecruited.strikes, b.enemies.strikes)
	}
}

func TestRoller_Hits(t *testing.T) {
	for _, tt := range []struct {
		attack, defense int
		want            bool
	}{
		{0, 0, true},  // 3 against 2
		{0, 1, false}, // 3 against 3
		{4, 5, false}, // 7 against 7
		{5, 5, true},  // 8 against 7
		{5, 7, false}, // 8 against 9
	} {
		roll := rolls(t, nil, map[int]int{5: tt.attack, 7: tt.defense})
		if got := roll.hits(Stats{Attack: 5}, Stats{Defense: 7}); got != tt.want {
			t.Errorf("rolls %d against %d: hit is %v, want %v", tt.attack, tt.defense, got, tt.want)
		}
	}
}

func TestRoller_Damage(t *testing.T) {
	for _, tt := range []struct{ strength, armor, want int }{{5, 0, 5}, {5, 3, 2}, {5, 6, 0}, {4, 0, 4}, {6, 0, 6}, {3, 3, 0}, {1, 7, 0}} {
		roll := rolls(t, map[int]int{5: 1}, map[int]int{5: tt.strength, 7: tt.armor})
		// Attack and defense don't matter.
		got, crit := roll.damage(Stats{Strength: 5, Attack: 99}, Stats{Armor: 7, Defense: 98})
		if got != tt.want {
			t.Errorf("strength %d against armor %d does %d, want %d", tt.strength, tt.armor, got, tt.want)
		}
		if want := tt.strength >= 5; crit != want {
			t.Errorf("strength %d of 5 is a crit: %v, want %v", tt.strength, crit, want)
		}
	}
	if got, _ := roller(randomRoll).damage(Stats{}, Stats{}); got != 1 {
		t.Errorf("no strength does %d, want 1", got)
	}
}

func TestRandomRoll_CoversTheWholeRange(t *testing.T) {
	for _, low := range []int{0, 1} {
		seen := map[int]bool{}
		for range 1000 {
			seen[randomRoll(low, 3)] = true
		}
		if len(seen) != 4-low || !seen[low] || !seen[3] {
			t.Errorf("rolled %v, want %d to 3", seen, low)
		}
	}
}

func TestFight_BlockedAttacksDoNoDamage(t *testing.T) {
	a := adventurerOn(image.Pt(5, 5))
	a.Entity.Stats = fighter(10, 0).Stats
	a.Health, a.AttackSpeed = 100, AttackNormal
	enemy := testEnemies(100, image.Pt(6, 5))[0]
	enemy.Defense = 1
	_, b := fightNow(a, nil, []*Enemy{enemy})
	if enemy.hurt != 0 || b.army.strikes != 8 || b.army.hits != 0 || b.army.damage != 0 {
		t.Errorf("enemy lost %d to %+v, want 8 blocked attacks", enemy.hurt, b.army)
	}
	// The enemy still hits, as the adventurer has no defense.
	if a.hurt != 1 || b.enemies.hits != 1 {
		t.Errorf("adventurer lost %d, want 1", a.hurt)
	}
}

func TestClink_OnlyWhenArmorStopsAHit(t *testing.T) {
	for name, tt := range map[string]struct {
		defense, armor int
		want           bool
	}{"hurt": {0, 1, false}, "stopped": {0, 2, true}, "blocked": {1, 2, false}} {
		a := adventurerOn(image.Pt(5, 5))
		a.Entity.Stats = fighter(2, 0).Stats
		a.Health = 100
		enemy := testEnemies(100, image.Pt(6, 5))[0]
		enemy.Defense, enemy.Armor = tt.defense, tt.armor
		playTick := liveFight(newBattle(1, highRoll, a, nil, []*Enemy{enemy}), a, enemy)
		shown := 0
		for tick := range phases[PhaseCombat].ticks {
			playTick()
			if enemy.scene.clinkTicks > 0 {
				shown++
				if tick < attackTicks || enemy.anim == hurtAnimation || a.scene.clinkTicks > 0 {
					t.Fatalf("%s: clink at the wrong time or place", name)
				}
			}
		}
		if want := map[bool]int{true: clinkDuration}[tt.want]; shown != want {
			t.Errorf("%s: clink shows for %d ticks, want %d", name, shown, want)
		}
	}
}

func TestClink_NotForHitsOnTheFallen(t *testing.T) {
	// Both attacks land together. The first one takes all the health, so the second does
	// no damage, but the armor didn't stop it.
	units := armyOn(10, image.Pt(5, 5), image.Pt(5, 5))
	enemy := testEnemies(10, image.Pt(6, 5))[0]
	a := adventurerOn(image.Pt(0, 0))
	playTick := liveFight(newBattle(1, highRoll, a, units, []*Enemy{enemy}), a, enemy)
	for range phases[PhaseCombat].ticks {
		playTick()
		if enemy.scene.clinkTicks > 0 {
			t.Fatal("clink above a fallen enemy")
		}
	}
}

func TestCrit_OnlyForHitsWithTheHighestStrength(t *testing.T) {
	// The adventurer attacks once, with a strength of up to 5.
	for name, tt := range map[string]struct {
		strength, defense, armor int
		want                     []*ebiten.Image
	}{
		"highest":            {5, 0, 0, []*ebiten.Image{critImage}},
		"one less":           {4, 0, 0, nil},
		"blocked":            {5, 1, 0, nil},
		"stopped by armor":   {5, 0, 7, []*ebiten.Image{clinkImage, critImage}},
		"one less and armor": {4, 0, 7, []*ebiten.Image{clinkImage}},
	} {
		a := adventurerOn(image.Pt(5, 5))
		a.Entity.Stats = fighter(5, 0).Stats
		a.Health = 100
		enemy := testEnemies(100, image.Pt(6, 5))[0]
		enemy.Defense, enemy.Armor = tt.defense, tt.armor
		roll := func(low, high int) int {
			if low == 1 && high == 5 {
				return tt.strength
			}
			return high
		}
		// The enemy hits back, so only what is above the enemy counts.
		playTick := liveFight(newBattle(1, roll, a, nil, []*Enemy{enemy}), a, enemy)
		shown := 0
		for tick := range phases[PhaseCombat].ticks {
			playTick()
			var got []*ebiten.Image
			for _, w := range hitWords([]occupant{enemy}, 15*tileSize) {
				got = append(got, w.image)
			}
			if len(got) == 0 {
				continue
			}
			shown++
			if tick < attackTicks || !slices.Equal(got, tt.want) {
				t.Fatalf("%s: wrong words in tick %d", name, tick)
			}
		}
		if want := map[bool]int{true: critDuration}[len(tt.want) > 0]; shown != want {
			t.Errorf("%s: shows for %d ticks, want %d", name, shown, want)
		}
	}
}

func TestHitWords_DontOverlap(t *testing.T) {
	var members []occupant
	for _, e := range testEnemies(10, image.Pt(5, 5), image.Pt(6, 5), image.Pt(6, 5), image.Pt(7, 5), image.Pt(0, 5), image.Pt(14, 5)) {
		e.scene.clinkTicks, e.scene.critTicks = 1, 1
		members = append(members, e)
	}
	words := hitWords(members, 15*tileSize)
	if len(words) != 2*len(members) {
		t.Errorf("got %d words, want a clink and a crit each", len(words))
	}
	for i, w := range words {
		if !w.spot.In(image.Rect(0, 0, 15*tileSize, 15*tileSize)) {
			t.Errorf("word %d is off the screen at %v", i, w.spot)
		}
		for _, other := range words[:i] {
			if w.spot.Overlaps(other.spot) {
				t.Errorf("words at %v and %v overlap", w.spot, other.spot)
			}
		}
	}
}

func TestFight_NextOpponentOnceTheirsFalls(t *testing.T) {
	// Everyone is next to everyone. Nobody changes opponent before theirs falls.
	for _, tt := range []struct {
		name              string
		health, wantHurts []int
	}{
		{"nobody falls", []int{1000, 1000, 1000}, []int{80, 80, 80}},
		{"first falls", []int{10, 1000, 1000}, []int{10, 150, 80}},
		{"tie goes to the lower one", []int{1000, 10, 1000}, []int{150, 10, 80}},
		{"closest one falls too", []int{10, 20, 1000}, []int{10, 20, 200}},
		{"nobody left", []int{10, 10, 10}, []int{10, 10, 10}},
	} {
		units := armyOn(10, image.Pt(5, 5), image.Pt(5, 5), image.Pt(5, 5))
		for _, u := range units {
			u.AttackSpeed = AttackNormal
		}
		enemies := testEnemies(100, image.Pt(6, 4), image.Pt(6, 5), image.Pt(6, 6))
		for i, e := range enemies {
			e.Health = tt.health[i]
		}
		_, b := fightNow(adventurerOn(image.Pt(0, 0)), units, enemies)
		if got := hurts(enemies); !slices.Equal(got, tt.wantHurts) {
			t.Errorf("%s: enemies lost %v, want %v", tt.name, got, tt.wantHurts)
		}
		if len(b.fought) != 1 {
			t.Errorf("%s: got %d fights, want 1", tt.name, len(b.fought))
		}
	}
}

func TestFight_FallenStopAttacking(t *testing.T) {
	// The enemy falls to the first attack, but still gets in its own.
	unit := armyOn(10, image.Pt(5, 5))[0]
	enemy := testEnemies(10, image.Pt(6, 5))[0]
	unit.AttackSpeed, enemy.AttackSpeed = AttackNormal, AttackNormal
	_, b := fightNow(adventurerOn(image.Pt(0, 0)), []*Unit{unit}, []*Enemy{enemy})
	if unit.hurt != 1 || b.enemies.strikes != 1 || b.unrecruited.strikes != 1 {
		t.Errorf("unit lost %d to %d attacks and attacked %d times, want 1 each", unit.hurt, b.enemies.strikes, b.unrecruited.strikes)
	}
}

func TestBattle_FightsShareTheAttacks(t *testing.T) {
	// Eight attacks go to the first and the second enemy in turn.
	a := adventurerOn(image.Pt(5, 5))
	a.Entity.Stats = fighter(10, 0).Stats
	a.Health, a.AttackSpeed = 100, AttackNormal
	enemies := loneEnemies(100, image.Pt(4, 5), image.Pt(6, 5))
	fightNow(a, nil, enemies)
	if got := hurts(enemies); !slices.Equal(got, []int{40, 40}) {
		t.Errorf("enemies lost %v, want 40 each", got)
	}
}
