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

	// rowTop and rowBottom are how far the two rows of a formation stand from the
	// middle of the tile, up and down the screen.
	rowTop    = -5
	rowBottom = 3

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
	groups := map[image.Point][]ranked{}
	for _, m := range c.members {
		p := m.standsOn()
		groups[p] = append(groups[p], ranked{m, positionAmong(m, groups[p])})
	}
	places := map[*Entity]offset{}
	for _, group := range groups {
		for i, place := range formation(group) {
			places[group[i].entity()] = place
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

// positionAmong returns the position that m has in the formation of its tile, where before are those
// listed there before it. The adventurer and the first unit of each army are at the front, with
// position 1. Those without an adventurer count in the order they are listed.
func positionAmong(m occupant, before []ranked) int {
	switch m := m.(type) {
	case *Adventurer:
		return 1
	case *Unit:
		if m.army != nil {
			return slices.Index(m.army.units, m) + 1
		}
	}
	position := 1
	for _, r := range before {
		if u, ok := r.occupant.(*Unit); ok && u.army == nil {
			position++
		} else if _, ok := r.occupant.(*Enemy); ok {
			position++
		}
	}
	return position
}

// formation sorts the entities on one tile by position and returns the place of each, from the
// middle of the tile. One stands in the middle, two stand one ahead of the other, three in a
// triangle, and more in two rows. Position 1 is at the front, which is up the screen for friendly
// entities and down for enemies. Two who both have position 1 stand side by side.
func formation(group []ranked) []offset {
	slices.SortStableFunc(group, func(a, b ranked) int {
		return cmp.Compare(a.position, b.position)
	})
	leaders := 0
	for _, r := range group {
		if r.position == 1 {
			leaders++
		}
	}
	if len(group) == 1 || len(group) == 2 && leaders == 2 {
		return row(group, 0)
	}
	ahead, behind := float64(rowTop), float64(rowBottom)
	if _, ok := group[0].occupant.(*Enemy); ok {
		ahead, behind = behind, ahead
	}
	if len(group) == 2 {
		places := row(group, 0)
		places[0].y, places[1].y = ahead, behind
		return places
	}
	// Everyone with position 1 is in the front row, as long as that leaves someone for the other.
	front := min(max(leaders, len(group)/2), len(group)-1)
	return append(row(group[:front], ahead), row(group[front:], behind)...)
}

// row spreads entities out from left to right around the middle of the tile.
func row(group []ranked, y float64) []offset {
	places := make([]offset, len(group))
	width := 0.0
	for i, r := range group {
		w := standingWidth * r.entity().scale() * spacing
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
