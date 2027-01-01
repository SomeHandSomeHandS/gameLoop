package game

import (
	"image"
	"slices"
	"testing"
)

// look is what an entity shows in one tick.
type look struct {
	anim   animation
	facing Dir
	health int
}

func TestScene_AttackThenReact(t *testing.T) {
	a := adventurerOn(image.Pt(5, 5))
	a.Entity.Stats = fighter(10, 0).Stats
	a.Health = 100
	// The one on the left falls, and the one on the right doesn't.
	enemies := loneEnemies(100, image.Pt(4, 5), image.Pt(6, 5))
	enemies[0].Health = 10
	// The adventurer attacks only once, so someone else has to hit the right one.
	other := NewUnit(fighter(10, 0), image.Pt(7, 5))
	other.Health = 100
	b := newBattle(1, highRoll, a, []*Unit{other}, enemies)
	playTick := liveFight(b, a, other, enemies[0], enemies[1])
	shown := map[*Entity][]look{}
	for range attackTicks + fallAnimation.ticks() + 100 {
		playTick()
		for _, m := range []occupant{a, enemies[0], enemies[1]} {
			e := m.entity()
			shown[e] = append(shown[e], look{e.anim, e.facing, e.shownHealth()})
		}
	}

	isAttack := func(an animation) bool { return slices.Contains(attackAnimations[:], an) }
	for _, tt := range []struct {
		name     string
		e        *Entity
		facing   Dir
		reaction animation
		before   int
	}{
		{"adventurer", &a.Entity, DirLeft, hurtAnimation, 100},
		{"left enemy", &enemies[0].Entity, DirRight, fallAnimation, 10},
		{"right enemy", &enemies[1].Entity, DirLeft, hurtAnimation, 100},
	} {
		for tick, got := range shown[tt.e][:attackTicks+tt.reaction.ticks()] {
			if got.facing != tt.facing {
				t.Fatalf("%s faces %v in tick %d, want %v", tt.name, got.facing, tick, tt.facing)
			}
			if tick < attackTicks {
				if !isAttack(got.anim) || got.health != tt.before {
					t.Fatalf("%s: got %+v during the attack", tt.name, got)
				}
			} else if got.anim != tt.reaction || got.health != tt.e.healthLeft() {
				t.Fatalf("%s: got %+v, want %+v", tt.name, got, tt.reaction)
			}
		}
	}

	if a.anim != idleAnimation {
		t.Errorf("adventurer plays %+v after the battle, want idle", a.anim)
	}
	if a.scene.playing {
		t.Error("adventurer's scene goes on after the battle")
	}
	if fallen := enemies[0]; fallen.anim != fallAnimation || fallen.anim.frameAt(fallen.tick) != fallAnimation.frames-1 {
		t.Errorf("fallen enemy is at tick %d of %+v, want the last frame of the fall", fallen.tick, fallen.anim)
	}
}

func TestScene_EveryAttackInStep(t *testing.T) {
	// The adventurer attacks eight times and the enemy once. The second attack is blocked.
	a := adventurerOn(image.Pt(5, 5))
	a.Entity.Stats = fighter(10, 1).Stats
	a.Health, a.AttackSpeed = 100, AttackNormal
	enemy := testEnemies(100, image.Pt(4, 5))[0]
	enemy.Defense, enemy.Strength = 2, 3
	b := newBattle(1, nil, a, nil, []*Enemy{enemy})
	exchange := 0
	b.roll = func(low, high int) int {
		switch high {
		case 1:
			exchange++
		case 2:
			if exchange != 2 {
				return 0
			}
		}
		return high
	}
	playTick := liveFight(b, a, enemy)

	want := []struct{ adventurer, enemy [2]bool }{
		// Whether each one attacks, and then whether they flinch.
		{[2]bool{true, true}, [2]bool{true, true}},
		{[2]bool{true, false}, [2]bool{false, false}},
	}
	for len(want) < AttackNormal.attacks() {
		want = append(want, struct{ adventurer, enemy [2]bool }{[2]bool{true, false}, [2]bool{false, true}})
	}
	for i, w := range want {
		var got struct{ adventurer, enemy [2]bool }
		for tick := range AttackNormal.pause() {
			playTick()
			for e, seen := range map[*Entity]*[2]bool{&a.Entity: &got.adventurer, &enemy.Entity: &got.enemy} {
				if tick < attackTicks {
					seen[0] = seen[0] || slices.Contains(attackAnimations[:], e.anim)
				} else {
					seen[1] = seen[1] || e.anim == hurtAnimation
				}
			}
		}
		if got != w {
			t.Errorf("exchange %d: attacks and flinches are %v, want %v", i, got, w)
		}
	}
	if enemy.shownHealth() != enemy.healthLeft() || a.shownHealth() != a.healthLeft() {
		t.Error("health bars don't show the health left")
	}
}

func TestScene_FlinchWaitsForTheAttack(t *testing.T) {
	// The second hit, from step 4, lands at tick 52. The adventurer's own second attack,
	// from step 6, runs until tick 68.
	a := adventurerOn(image.Pt(5, 5))
	a.Health, a.AttackSpeed = 100, AttackNormal
	enemy := testEnemies(100, image.Pt(4, 5))[0]
	enemy.Strength, enemy.AttackSpeed = 10, AttackFast
	playTick := liveFight(newBattle(1, highRoll, a, nil, []*Enemy{enemy}), a, enemy)
	for tick := range 81 {
		playTick()
		if got, want := slices.Contains(attackAnimations[:], a.anim), tick < 20 || tick >= 48 && tick < 68; got != want {
			t.Errorf("tick %d: attack shows is %v, want %v", tick, got, want)
		}
		if got, want := a.anim == hurtAnimation, tick >= 20 && tick < 32 || tick >= 68 && tick < 80; got != want {
			t.Errorf("tick %d: flinch shows is %v, want %v", tick, got, want)
		}
		want := 0
		if tick >= 20 {
			want = 10
		}
		if tick >= 52 {
			want = 20
		}
		if got := a.Health - a.shownHealth(); got != want {
			t.Errorf("tick %d: health bar is down by %d, want %d", tick, got, want)
		}
	}
}

func TestScene_FitsInCombat(t *testing.T) {
	for _, attack := range attackAnimations {
		if attack.ticks() != attackTicks {
			t.Errorf("an attack takes %d ticks and another %d", attack.ticks(), attackTicks)
		}
	}
	for speed, info := range attackSpeeds {
		if combatSteps%info.every != 0 {
			t.Errorf("%v: attacks every %d steps don't fit evenly in %d", speed, info.every, combatSteps)
		}
		between := speed.pause()
		if attackTicks+hurtAnimation.ticks() > between {
			t.Errorf("%v: attacking and flinching takes longer than the %d ticks between attacks", speed, between)
		}
		// The scene starts on the second tick.
		last := (speed.attacks() - 1) * between
		if ticks := 1 + last + attackTicks + fallAnimation.ticks(); ticks > phases[PhaseCombat].ticks {
			t.Errorf("%v: the longest battle takes %d ticks, but combat has %d", speed, ticks, phases[PhaseCombat].ticks)
		}
	}
}

func TestScene_EveryEntityHasTheFrames(t *testing.T) {
	g := newTestGame(t)
	for _, kinds := range []map[string]Entity{g.entities.adventurers, g.entities.units, g.entities.enemies} {
		for name, e := range kinds {
			for _, a := range usedAnimations {
				for col := range a.frames {
					if e.sprites.frame(a.row, col).Bounds().Size() != image.Pt(spriteSize, spriteSize) {
						t.Errorf("%s: row %d frame %d is outside the sheet", name, a.row, col)
					}
				}
			}
		}
	}
}

func TestTurn_FallenStayUntilCombatEnds(t *testing.T) {
	g := newTestGame(t)
	e := g.enemies[0]
	e.hurt = e.Health - 1
	g.player.x, g.player.y = unitPosition(e.on.Add(image.Pt(1, 0)))
	playUntil(t, g, PhaseCombat)
	g.playTick(Orders{attacking: true, target: middleOf(e)})
	for g.phases.current == PhaseCombat {
		if e.healthLeft() != 0 || !slices.Contains(g.enemies, e) || !slices.Contains(g.crowd.members, occupant(e)) {
			t.Fatalf("enemy with %d health left the map with %d ticks to go", e.healthLeft(), g.phases.ticksLeft())
		}
		g.playTick(Orders{})
	}
	if slices.Contains(g.enemies, e) || slices.Contains(g.crowd.members, occupant(e)) {
		t.Error("fallen enemy is still on the map after combat")
	}
}

func TestTurn_FallenAdventurerCantLeaveTheMap(t *testing.T) {
	g := newTestGame(t)
	g.enemies[0].Strength, g.enemies[0].Attack = 99, 99
	level := g.levels.current
	g.player.x, g.player.y = unitPosition(g.enemies[0].on.Add(image.Pt(1, 0)))
	g.player.hurt = g.player.Health - 1
	playUntil(t, g, PhaseCombat)
	g.playTick(Orders{})
	g.nextLevel()
	if g.levels.current != level {
		t.Fatal("got to the next map without health")
	}
	playUntil(t, g, PhaseSecond)
	if g.mode != ModeDefeat || !slices.Contains(g.crowd.members, occupant(g.player)) {
		t.Error("want the adventurer lying on the map after the defeat")
	}
}
