package game

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestHeldDir(t *testing.T) {
	tests := []struct {
		name string
		held map[ebiten.Key]int
		dir  Dir
		ok   bool
	}{
		{"none", nil, 0, false},
		{"other key", map[ebiten.Key]int{ebiten.KeySpace: 5}, 0, false},
		{"up", map[ebiten.Key]int{ebiten.KeyArrowUp: 1}, DirUp, true},
		{"right", map[ebiten.Key]int{ebiten.KeyArrowRight: 30}, DirRight, true},
		{"down", map[ebiten.Key]int{ebiten.KeyArrowDown: 30}, DirDown, true},
		{"left", map[ebiten.Key]int{ebiten.KeyArrowLeft: 30}, DirLeft, true},
		{"newest wins", map[ebiten.Key]int{ebiten.KeyArrowUp: 30, ebiten.KeyArrowRight: 2}, DirRight, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir, ok := heldDir(func(k ebiten.Key) int { return tt.held[k] })
			if dir != tt.dir || ok != tt.ok {
				t.Fatalf("got %v, %v; want %v, %v", dir, ok, tt.dir, tt.ok)
			}
		})
	}
}

func TestStep(t *testing.T) {
	tests := []struct {
		name         string
		x, y         float64
		dir          Dir
		wantX, wantY float64
	}{
		{"up", 50, 50, DirUp, 50, 50 - walkSpeed},
		{"right", 50, 50, DirRight, 50 + walkSpeed, 50},
		{"down", 50, 50, DirDown, 50, 50 + walkSpeed},
		{"left", 50, 50, DirLeft, 50 - walkSpeed, 50},
		{"stops at top", 50, 0, DirUp, 50, 0},
		{"stops at right", 100, 50, DirRight, 100, 50},
		{"stops at bottom", 50, 100, DirDown, 50, 100},
		{"stops at left", 0, 50, DirLeft, 0, 50},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x, y := step(tt.x, tt.y, tt.dir, 100, 100)
			if x != tt.wantX || y != tt.wantY {
				t.Fatalf("got %v, %v; want %v, %v", x, y, tt.wantX, tt.wantY)
			}
		})
	}
}
