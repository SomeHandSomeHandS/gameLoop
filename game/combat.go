package game

import (
	"image"
	"slices"
)

// Enemy is an entity that the adventurer and the units fight. It stands still on
// its tile, which nobody else can enter, and doesn't hit back.
type Enemy struct {
	Entity

	on image.Point
	// beside is the second tile that a Boss holds. For others it is the same as on.
	beside image.Point
}

// NewEnemies places one enemy on each tile, all of the same kind.
func NewEnemies(entity Entity, tiles []image.Point) []*Enemy {
	enemies := make([]*Enemy, len(tiles))
	for i, tile := range tiles {
		x, y := unitPosition(tile)
		enemies[i] = &Enemy{Entity: entity.placedAt(x, y), on: tile, beside: tile}
	}
	return enemies
}

// NewBoss places a boss, which is wide enough to hold two tiles: the given one and
// the one to its right. It stands in the middle of the two.
func NewBoss(entity Entity, tile image.Point) *Enemy {
	left, right := bossTiles(tile)
	x, y := unitPosition(left)
	return &Enemy{Entity: entity.placedAt(x+tileSize/2, y), on: left, beside: right}
}

// bossTiles returns the two tiles that a boss placed on tile holds.
func bossTiles(tile image.Point) (left, right image.Point) {
	return tile, tile.Add(dirSteps[DirRight])
}

func (e *Enemy) occupied() [2]image.Point {
	return [2]image.Point{e.on, e.beside}
}

func (e *Enemy) standsOn() image.Point {
	return e.on
}

// holds reports whether the enemy stands on p.
func (e *Enemy) holds(p image.Point) bool {
	return p == e.on || p == e.beside
}

// touches reports whether p is next to the enemy, at a side or a corner.
func (e *Enemy) touches(p image.Point) bool {
	return !e.holds(p) && (adjacent(p, e.on) || adjacent(p, e.beside))
}

// damage returns how much health a hit by attacker takes from target. A hit
// always takes at least 1, so that every fight ends.
func damage(attacker, target Stats) int {
	return max(1, attacker.Strength+attacker.Attack-target.Armor-target.Defense)
}

// fight lets the adventurer and each unit, recruited or not, hit one enemy on a tile
// next to theirs, and returns the enemies that are left. Of several enemies in reach, it
// hits the one with the least health.
func fight(a *Adventurer, units []*Unit, enemies []*Enemy) []*Enemy {
	hit := func(attacker occupant) {
		var target *Enemy
		for _, e := range enemies {
			if e.healthLeft() > 0 && e.touches(attacker.standsOn()) &&
				(target == nil || e.healthLeft() < target.healthLeft()) {
				target = e
			}
		}
		if target != nil {
			target.hurt += damage(attacker.entity().Stats, target.Stats)
		}
	}
	hit(a)
	for _, u := range units {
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
