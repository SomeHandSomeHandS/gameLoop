package game

import (
	"image"
	"slices"
)

// foesAt returns everyone in the enemy armies that have someone on p or next to it.
func (c *Crowd) foesAt(p image.Point) []*Enemy {
	if c == nil {
		return nil
	}
	var foes []*Enemy
	for _, army := range enemyArmies(c.enemies()) {
		if slices.ContainsFunc(army, func(r ranked) bool {
			e := r.occupant.(*Enemy)
			return e.holds(p) || e.touches(p)
		}) {
			for _, r := range army {
				foes = append(foes, r.occupant.(*Enemy))
			}
		}
	}
	return foes
}
