package game

import (
	"image"
	"slices"
)

// friendlyCap limits how many friendly entities can be on the map at once: the
// counts of their sizes together can't be more than this.
const friendlyCap = 20

// Crowd is everyone on the map. It limits how many entities can be on a tile at
// once: their sizes together can't take up more than the tile's capacity.
type Crowd struct {
	board   *Board
	members []occupant
}

// occupant is an Adventurer, a Unit or an Enemy.
type occupant interface {
	entity() *Entity
	// occupied returns the tiles that it takes up space on. The two can be the same.
	occupied() [2]image.Point
	// standsOn returns the tile that it is on, or is walking to.
	standsOn() image.Point
}

// NewCrowd puts everyone in one crowd. They stay where they are, even if that is
// too many on one tile, but nobody else can join them there.
func NewCrowd(board *Board, adventurer *Adventurer, units []*Unit) *Crowd {
	c := &Crowd{board: board, members: []occupant{adventurer}}
	for _, u := range units {
		c.members = append(c.members, u)
	}
	for _, m := range c.members {
		m.entity().crowd = c
	}
	return c
}

// addUnit puts one more unit in the crowd.
func (c *Crowd) addUnit(u *Unit) {
	c.members = append(c.members, u)
	u.crowd = c
}

// friendlyCount returns what the adventurer and all the units, recruited or not,
// count together toward friendlyCap.
func (c *Crowd) friendlyCount() int {
	total := 0
	for _, m := range c.members {
		if _, ok := m.(*Enemy); !ok {
			total += m.entity().Size.count()
		}
	}
	return total
}

// canAdd reports whether one more friendly entity of this size stays within
// friendlyCap.
func (c *Crowd) canAdd(s Size) bool {
	return c.friendlyCount()+s.count() <= friendlyCap
}

// addEnemies puts enemies in the crowd too.
func (c *Crowd) addEnemies(enemies []*Enemy) {
	for _, e := range enemies {
		c.members = append(c.members, e)
		e.crowd = c
	}
}

// removeDefeated takes out everyone who has no health left, except an adventurer, whose
// fall ends the level.
func (c *Crowd) removeDefeated() {
	c.members = slices.DeleteFunc(c.members, func(m occupant) bool {
		_, adventurer := m.(*Adventurer)
		return !adventurer && m.entity().healthLeft() <= 0
	})
}

// enemyOn reports whether an enemy holds p.
func (c *Crowd) enemyOn(p image.Point) bool {
	return slices.ContainsFunc(c.members, func(m occupant) bool {
		e, ok := m.(*Enemy)
		return ok && e.holds(p)
	})
}

// enemies returns all the enemies on the map.
func (c *Crowd) enemies() []*Enemy {
	var enemies []*Enemy
	for _, m := range c.members {
		if e, ok := m.(*Enemy); ok {
			enemies = append(enemies, e)
		}
	}
	return enemies
}

// used returns how much space is taken on each tile, leaving out one entity and the
// adventurer, who doesn't count. With
// standingOnly it also leaves out everyone who is moving, and so about to make room.
func (c *Crowd) used(except *Entity, standingOnly bool) [tilesPerLayer]float64 {
	var used [tilesPerLayer]float64
	for _, m := range c.members {
		e := m.entity()
		if _, ok := m.(*Adventurer); ok || e == except || standingOnly && e.moving {
			continue
		}
		tiles := m.occupied()
		for i, p := range tiles {
			if onMap(p) && (i == 0 || p != tiles[0]) {
				used[tileIndex(p)] += e.Size.space()
			}
		}
	}
	return used
}

// fullTiles reports for each tile whether e doesn't fit on it. With standingOnly
// it counts only entities that are standing still. Nobody fits on an enemy's tile.
func (e *Entity) fullTiles(standingOnly bool) [tilesPerLayer]bool {
	var full [tilesPerLayer]bool
	if e.crowd == nil {
		return full
	}
	for i, used := range e.crowd.used(e, standingOnly) {
		full[i] = used+e.Size.space() > e.crowd.board.tiles[i].Capacity
	}
	for _, m := range e.crowd.members {
		if enemy, ok := m.(*Enemy); ok {
			for _, p := range enemy.occupied() {
				full[tileIndex(p)] = true
			}
		}
	}
	return full
}

// fits reports whether there is room for e on p right now.
func (e *Entity) fits(p image.Point) bool {
	return onMap(p) && !e.fullTiles(false)[tileIndex(p)]
}
