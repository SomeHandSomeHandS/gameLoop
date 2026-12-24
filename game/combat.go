package game

import (
	"image"
	"slices"
)

// Enemy is an entity that the adventurer and its army fight. It stands still on
// its tile, which nobody else can enter, and doesn't hit back.
type Enemy struct {
	Entity

	on image.Point
}

// NewEnemies places one enemy on each tile, all of the same kind.
func NewEnemies(entity Entity, tiles []image.Point) []*Enemy {
	enemies := make([]*Enemy, len(tiles))
	for i, tile := range tiles {
		x, y := unitPosition(tile)
		enemies[i] = &Enemy{Entity: entity.placedAt(x, y), on: tile}
	}
	return enemies
}

func (e *Enemy) occupied() [2]image.Point {
	return [2]image.Point{e.on, e.on}
}

func (e *Enemy) standsOn() image.Point {
	return e.on
}

// damage returns how much health a hit by attacker takes from target. A hit
// always takes at least 1, so that every fight ends.
func damage(attacker, target Stats) int {
	return max(1, attacker.Strength+attacker.Attack-target.Armor-target.Defense)
}

// fight lets the adventurer and each unit in its army hit one enemy on a tile next
// to theirs, and returns the enemies that are left. Of several enemies in reach, it
// hits the one with the least health.
func fight(a *Adventurer, enemies []*Enemy) []*Enemy {
	hit := func(attacker occupant) {
		var target *Enemy
		for _, e := range enemies {
			if e.healthLeft() > 0 && adjacent(attacker.standsOn(), e.on) &&
				(target == nil || e.healthLeft() < target.healthLeft()) {
				target = e
			}
		}
		if target != nil {
			target.hurt += damage(attacker.entity().Stats, target.Stats)
		}
	}
	hit(a)
	for _, u := range a.army.units {
		hit(u)
	}
	return slices.DeleteFunc(slices.Clone(enemies), func(e *Enemy) bool {
		return e.healthLeft() <= 0
	})
}

// adjacent reports whether two tiles touch, at a side or a corner.
func adjacent(p, q image.Point) bool {
	d := p.Sub(q)
	return max(d.X, -d.X, d.Y, -d.Y) == 1
}
