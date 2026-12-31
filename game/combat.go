package game

import (
	"image"
	"math/rand/v2"
	"slices"
)

// Enemy is an entity that the adventurer and the units fight. It stands still on
// its tile, which only other enemies can share, and hits back in every fight.
type Enemy struct {
	Entity

	on image.Point
	// beside is the second tile that a Boss holds. For others it is the same as on.
	beside image.Point
	// boss sets a Boss apart from other enemies.
	boss bool
}

// NewEnemies places one enemy for each time a tile is listed, all of the same kind.
func NewEnemies(entity Entity, tiles []image.Point) []*Enemy {
	enemies := make([]*Enemy, len(tiles))
	for i, tile := range tiles {
		x, y := unitPosition(tile)
		enemies[i] = &Enemy{Entity: entity.placedAt(x, y), on: tile, beside: tile}
	}
	return enemies
}

// enemyArmies splits the enemies into armies of those who stand together. A boss is
// always alone.
func enemyArmies(enemies []*Enemy) [][]ranked {
	var others []*Enemy
	var armies [][]ranked
	for _, e := range enemies {
		if e.boss {
			armies = append(armies, rank([]*Enemy{e}))
		} else {
			others = append(others, e)
		}
	}
	return append(armies, armiesOf(others)...)
}

// NewBoss places a boss, which is wide enough to hold two tiles: the given one and
// the one to its right. It stands in the middle of the two.
func NewBoss(entity Entity, tile image.Point) *Enemy {
	left, right := bossTiles(tile)
	x, y := unitPosition(left)
	return &Enemy{Entity: entity.placedAt(x+tileSize/2, y), on: left, beside: right, boss: true}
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

// baseAttack and baseDefense are what every attack and every defense count for before the
// rolls are added.
const (
	baseAttack  = 3
	baseDefense = 2
)

// roller returns a roll from low up to and including high. Fights that run at the same
// time share it.
type roller func(low, high int) int

// randomRoll is the roller for play, in which every result is equally likely.
func randomRoll(low, high int) int {
	return low + rand.IntN(high-low+1)
}

// hits rolls for one attack, and reports whether it gets through the target's defense.
// If both come to the same, it is blocked.
func (roll roller) hits(attacker, target Stats) bool {
	return baseAttack+roll(0, attacker.Attack) > baseDefense+roll(0, target.Defense)
}

// damage rolls for how much health a hit takes from target. It is 0 if the armor stops
// it. Strength always counts for at least 1.
func (roll roller) damage(attacker, target Stats) int {
	return max(0, roll(1, max(1, attacker.Strength))-roll(0, target.Armor))
}

// standing returns the enemies that have health left.
func standing(enemies []*Enemy) []*Enemy {
	return slices.DeleteFunc(slices.Clone(enemies), func(e *Enemy) bool {
		return e.healthLeft() <= 0
	})
}

// adjacent reports whether two tiles touch, at a side or a corner.
func adjacent(p, q image.Point) bool {
	return tilesApart(p, q) == 1
}

// tilesApart returns how many steps it is from p to q, when diagonal ones count too.
func tilesApart(p, q image.Point) int {
	d := p.Sub(q)
	return max(d.X, -d.X, d.Y, -d.Y)
}
