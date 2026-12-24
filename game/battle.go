package game

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// battle is what happened in one round of hits: a line for each side in it.
type battle struct {
	// army is the adventurer with its units, and unrecruited is the units in no army.
	army, unrecruited side
	// boss and enemies are the other side: the boss, and everyone else.
	boss, enemies side
}

// side adds up a group of entities in a battle.
type side struct {
	name  string
	count int
	// damage is how much health the group took from its targets.
	damage int
	// health is what the group has left after the battle, out of fullHealth.
	health, fullHealth int
}

// add counts an entity in, with the health it has now.
func (s *side) add(e *Entity) {
	s.count++
	s.health += e.healthLeft()
	s.fullHealth += e.Health
}

func (s side) String() string {
	return battleLine(s.name, fmt.Sprint(s.damage), fmt.Sprintf("%d/%d", s.health, s.fullHealth))
}

// battleLine sets out one line of the battle stats in columns. A long name is cut off.
func battleLine(name, damage, health string) string {
	return fmt.Sprintf("%-14.14s %6s %11s", name, damage, health)
}

// lines returns the battle stats to show, without the sides that nobody was on.
func (b *battle) lines() []string {
	lines := []string{battleLine("Battle", "Damage", "HP left")}
	for _, s := range []side{b.army, b.unrecruited, b.boss, b.enemies} {
		if s.count > 0 {
			lines = append(lines, s.String())
		}
	}
	return lines
}

// draw shows the battle stats at the bottom of the screen.
func (b *battle) draw(screen *ebiten.Image) {
	// These are the size of a character that DebugPrint draws.
	const charWidth, lineHeight = 6, 16
	const margin = 4
	lines := b.lines()
	width, height := len(lines[0])*charWidth+2*margin, len(lines)*lineHeight+margin
	left, top := (screenWidth-width)/2, screenHeight-height-margin
	vector.FillRect(screen, float32(left), float32(top), float32(width), float32(height), color.RGBA{A: 200}, false)
	ebitenutil.DebugPrintAt(screen, strings.Join(lines, "\n"), left+margin, top)
}
