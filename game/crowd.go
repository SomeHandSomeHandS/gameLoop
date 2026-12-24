package game

import "image"

// Crowd is everyone on the map. It limits how many entities can be on a tile at
// once: their sizes together can't take up more than the tile's capacity. An entity
// that is too big for a tile can still have it to itself.
type Crowd struct {
	board   *Board
	members []occupant
}

// occupant is an Adventurer or a Unit.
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

// used returns how much space is taken on each tile, leaving out one entity. With
// standingOnly it also leaves out everyone who is moving, and so about to make room.
func (c *Crowd) used(except *Entity, standingOnly bool) [tilesPerLayer]float64 {
	var used [tilesPerLayer]float64
	for _, m := range c.members {
		e := m.entity()
		if e == except || standingOnly && e.moving {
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
// it counts only entities that are standing still.
func (e *Entity) fullTiles(standingOnly bool) [tilesPerLayer]bool {
	var full [tilesPerLayer]bool
	if e.crowd == nil {
		return full
	}
	for i, used := range e.crowd.used(e, standingOnly) {
		full[i] = used > 0 && used+e.Size.space() > e.crowd.board.tiles[i].Capacity
	}
	return full
}

// fits reports whether there is room for e on p right now.
func (e *Entity) fits(p image.Point) bool {
	return onMap(p) && !e.fullTiles(false)[tileIndex(p)]
}
