package game

import (
	"image"
	"slices"
)

// ranked is someone in an army with its position there, counted from 1. The
// position decides whom it hits.
type ranked struct {
	occupant
	position int
}

func (r ranked) standing() bool {
	return r.entity().healthLeft() > 0
}

// rank gives everyone a position in the order they are listed.
func rank[T occupant](members []T) []ranked {
	ranks := make([]ranked, len(members))
	for i, m := range members {
		ranks[i] = ranked{m, i + 1}
	}
	return ranks
}

// ranks returns the adventurer with the army attached to it, if any. The adventurer has
// position 1, and the units follow in the order they were recruited. When someone falls, the
// ones behind move up.
func (a *Adventurer) ranks() []ranked {
	members := []occupant{a}
	if army := a.attached(); army != nil {
		for _, u := range army.units {
			members = append(members, u)
		}
	}
	return rank(members)
}

// detachedRanks returns the adventurer's other armies, whose first unit has position 1.
func (a *Adventurer) detachedRanks() [][]ranked {
	var ranks [][]ranked
	for _, army := range a.armies {
		if !army.attached() {
			ranks = append(ranks, rank(army.units))
		}
	}
	return ranks
}

// armiesOf splits members into armies: those who stand together are in the same one, also
// through others. It ranks each army in the order of members.
func armiesOf[T occupant](members []T) [][]ranked {
	var armies [][]T
	for _, m := range members {
		// Join all the armies that m links.
		joined := []T{}
		var apart [][]T
		for _, army := range armies {
			if slices.ContainsFunc(army, func(o T) bool { return together(m, o) }) {
				joined = append(joined, army...)
			} else {
				apart = append(apart, army)
			}
		}
		armies = append(apart, append(joined, m))
	}
	// Joining can mix up the order.
	order := func(m T) int { return slices.IndexFunc(members, func(o T) bool { return o.entity() == m.entity() }) }
	var ranks [][]ranked
	for _, army := range armies {
		slices.SortFunc(army, func(a, b T) int { return order(a) - order(b) })
		ranks = append(ranks, rank(army))
	}
	slices.SortFunc(ranks, func(a, b []ranked) int {
		return order(a[0].occupant.(T)) - order(b[0].occupant.(T))
	})
	return ranks
}

// together reports whether two entities stand on the same tile or on tiles that touch,
// at a side or a corner.
func together(a, b occupant) bool {
	for _, p := range standingTiles(a) {
		for _, q := range standingTiles(b) {
			if p == q || adjacent(p, q) {
				return true
			}
		}
	}
	return false
}

// facing reports whether m stands next to enemy.
func facing(m, enemy ranked) bool {
	return enemy.occupant.(*Enemy).touches(m.standsOn())
}

// standingTiles returns the tiles that someone stands on, which is one unless it is a
// boss.
func standingTiles(m occupant) []image.Point {
	if e, ok := m.(*Enemy); ok {
		return []image.Point{e.on, e.beside}
	}
	return []image.Point{m.standsOn()}
}

// opponent returns whom someone at position hits: the one still standing at the same
// position, or else at the closest one. Of two equally close, it is the lower
// position. It returns false if nobody is standing.
func opponent(position int, others []ranked) (ranked, bool) {
	var best ranked
	distance := func(r ranked) int { return max(r.position-position, position-r.position) }
	for _, r := range others {
		if !r.standing() {
			continue
		}
		if best.occupant == nil || distance(r) < distance(best) ||
			distance(r) == distance(best) && r.position < best.position {
			best = r
		}
	}
	return best, best.occupant != nil
}
