package game

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestLayout(t *testing.T) {
	g := newTestGame(t)
	width, height := g.Layout(999, 999)

	if width != 480 || height != 255 {
		t.Fatalf("expected layout 480x255, got %dx%d", width, height)
	}
}

func TestShouldEndGame(t *testing.T) {
	if !shouldEndGame(func(key ebiten.Key) bool {
		return key == ebiten.KeyEscape
	}) {
		t.Fatal("expected Escape to end the game")
	}

	if shouldEndGame(func(key ebiten.Key) bool {
		return key == ebiten.KeySpace
	}) {
		t.Fatal("space should not end the game")
	}
}
