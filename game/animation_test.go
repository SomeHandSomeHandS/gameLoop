package game

import (
	"image"
	"testing"
)

func TestAnimationFrameAt(t *testing.T) {
	a := animation{frames: 3, ticksPerFrame: 2}

	for tick, want := range []int{0, 0, 1, 1, 2, 2, 0} {
		if got := a.frameAt(tick); got != want {
			t.Errorf("tick %d: expected frame %d, got %d", tick, want, got)
		}
	}
}

func TestFramesMatchSpriteSheet(t *testing.T) {
	s, err := loadSprites("../adventurer_sprite_sheet_v1.1.png")
	if err != nil {
		t.Fatal(err)
	}

	for _, a := range []animation{idleAnimation, runAnimation} {
		for col := 0; col < a.frames; col++ {
			want := image.Rect(col*32, a.row*32, (col+1)*32, (a.row+1)*32)
			if got := s.frame(a.row, col).Bounds(); got != want {
				t.Errorf("row %d frame %d: expected %v, got %v", a.row, col, want, got)
			}
		}
	}
}

func TestEntityRestartsAnimationWhenMovingChanges(t *testing.T) {
	p := NewAdventurer(testEntity, 0, 0)
	for i := 0; i < 20; i++ {
		p.Animate()
	}

	p.moving = true
	p.Animate()
	if p.anim != runAnimation || p.tick != 0 {
		t.Fatalf("expected run animation at tick 0, got %+v at tick %d", p.anim, p.tick)
	}

	p.Animate()
	p.moving = false
	p.Animate()
	if p.anim != idleAnimation || p.tick != 0 {
		t.Fatalf("expected idle animation at tick 0, got %+v at tick %d", p.anim, p.tick)
	}
}
