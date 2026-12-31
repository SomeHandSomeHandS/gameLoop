package game

import (
	"cmp"
	"image"
	"slices"
)

const (
	// slideSpeed is how fast entities move to their place in a formation, in
	// screen pixels per tick.
	slideSpeed = 1

	// rowBack and rowFront are how far the two rows of a formation stand from the
	// middle of the tile, up and down the screen.
	rowBack  = -5
	rowFront = 3

	// spacing is how far apart entities in a row stand, where 1 puts them side by
	// side without overlapping. A tile is too narrow for that, and going far over
	// its edges would cover whoever is on the next tile.
	spacing = 0.75
)

// offset is how far from its position an entity is drawn, in screen pixels.
type offset struct {
	x, y float64
}

// arrange moves everyone one tick closer to their place in the formation of their tile,
// which is its middle for those who are alone there. It changes only where they are drawn, not where they are.
func (c *Crowd) arrange() {
	groups := map[image.Point][]*Entity{}
	for _, m := range c.members {
		groups[m.standsOn()] = append(groups[m.standsOn()], m.entity())
	}
	places := map[*Entity]offset{}
	for _, group := range groups {
		for i, place := range formation(group) {
			places[group[i]] = place
		}
	}

	for _, m := range c.members {
		e := m.entity()
		place := places[e]
		if _, ok := m.(*Adventurer); ok {
			// An adventurer can be anywhere on the tile, and is drawn exactly there
			// while walking.
			if e.moving {
				place = offset{}
			} else {
				middleX, middleY := unitPosition(m.standsOn())
				place.x += middleX - e.x
				place.y += middleY - e.y
			}
		}
		e.shift.x = approach(e.shift.x, place.x, slideSpeed)
		e.shift.y = approach(e.shift.y, place.y, slideSpeed)
	}
}

// settle puts everyone in their place at once.
func (c *Crowd) settle() {
	for range 2 * tileSize / slideSpeed {
		c.arrange()
	}
}

// formation sorts the entities on one tile and returns the place of each, from
// the middle of the tile. One stands in the middle, two stand side by side, three in a triangle, and more in
// two rows. The biggest are at the back, so that they don't hide the others.
func formation(group []*Entity) []offset {
	slices.SortStableFunc(group, func(a, b *Entity) int {
		return cmp.Compare(b.Size, a.Size)
	})
	if len(group) <= 2 {
		return row(group, 0)
	}
	back := len(group) / 2
	return append(row(group[:back], rowBack), row(group[back:], rowFront)...)
}

// row spreads entities out from left to right around the middle of the tile.
func row(group []*Entity, y float64) []offset {
	places := make([]offset, len(group))
	width := 0.0
	for i, e := range group {
		w := standingWidth * e.scale() * spacing
		places[i] = offset{width + w/2, y}
		width += w
	}
	for i := range places {
		places[i].x -= width / 2
	}
	return places
}

// drawOrder returns everyone from the back to the front, so that whoever stands
// further down the screen is drawn over those behind.
func (c *Crowd) drawOrder() []occupant {
	order := slices.Clone(c.members)
	slices.SortStableFunc(order, func(a, b occupant) int {
		_, ay := a.entity().drawnFeet()
		_, by := b.entity().drawnFeet()
		return cmp.Compare(ay, by)
	})
	return order
}
