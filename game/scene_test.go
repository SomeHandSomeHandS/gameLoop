package game

import (
	"image"
	"slices"
	"testing"
)

func TestScene_AttackThenReact(t *testing.T) {
	a := adventurerOn(image.Pt(5, 5))
	a.Entity.Stats = fighter(10, 0).Stats
	a.Health = 100
	// The one on the left falls, and the one on the right doesn't.
	enemies := loneEnemies(100, image.Pt(4, 5), image.Pt(6, 5))
	enemies[0].Health = 10
	fightNow(a, nil, enemies)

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
		if tt.e.scene.facing != tt.facing {
			t.Errorf("%s faces %v, want %v", tt.name, tt.e.scene.facing, tt.facing)
		}
		tt.e.Animate()
		for range attackAnimations[0].ticks() {
			if !isAttack(tt.e.anim) || tt.e.shownHealth() != tt.before {
				t.Fatalf("%s: got %+v with %d health shown during the attack", tt.name, tt.e.anim, tt.e.shownHealth())
			}
			tt.e.Animate()
		}
		for range tt.reaction.ticks() {
			if tt.e.anim != tt.reaction || tt.e.shownHealth() != tt.e.healthLeft() {
				t.Fatalf("%s: got %+v with %d health shown, want %+v", tt.name, tt.e.anim, tt.e.shownHealth(), tt.reaction)
			}
			tt.e.Animate()
		}
	}

	if a.anim != idleAnimation || len(a.scene.anims) != 0 {
		t.Errorf("adventurer plays %+v after the battle, want idle", a.anim)
	}
	for range 100 {
		enemies[0].Animate()
	}
	if fallen := enemies[0]; fallen.anim != fallAnimation || fallen.anim.frameAt(fallen.tick) != fallAnimation.frames-1 {
		t.Errorf("fallen enemy is at tick %d of %+v, want the last frame of the fall", fallen.tick, fallen.anim)
	}
}

func TestScene_FitsInCombat(t *testing.T) {
	for _, attack := range attackAnimations {
		// The scene starts on the second tick.
		if ticks := 1 + attack.ticks() + max(hurtAnimation.ticks(), fallAnimation.ticks()); ticks > phases[PhaseCombat].ticks {
			t.Errorf("attacking and falling takes %d ticks, but combat has %d", ticks, phases[PhaseCombat].ticks)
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
	g.playTick(Orders{})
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
