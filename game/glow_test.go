package game

import (
	"image"
	"image/color"
	"maps"
	"testing"
)

func TestGlowAt(t *testing.T) {
	dim, bright := glowAt(0), glowAt(glowTicks/2)
	if dim[0] != glowDim || bright[0] != glowBright || glowAt(glowTicks) != dim {
		t.Errorf("outline goes from %v to %v and back to %v", dim[0], bright[0], glowAt(glowTicks)[0])
	}
	for tick := range glowTicks {
		glow := glowAt(tick)
		for i := 1; i < len(glow); i++ {
			if glow[i] < 0 || glow[i] > glow[i-1] {
				t.Fatalf("tick %d: %v doesn't fade out", tick, glow)
			}
		}
	}
	if dim[glowReach] != 0 || bright[glowReach] == 0 {
		t.Errorf("glow doesn't reach further when bright: %v, %v", dim, bright)
	}
}

func TestOccupiedColors(t *testing.T) {
	g := newBossGame(t)
	fallen := g.units[0]
	fallen.hurt = fallen.Health
	got := g.crowd.occupiedColors()
	want := map[image.Point]color.NRGBA{
		g.player.tile(): friendlyTileColor,
		g.boss.on:       enemyTileColor,
		{X: 7, Y: 6}:    enemyTileColor,
	}
	for _, u := range g.units[1:] {
		want[u.to] = friendlyTileColor
	}
	if !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
