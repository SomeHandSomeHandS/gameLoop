package game

import (
	"image"
	"slices"
)

// moveToGoal moves the army one tick to its goal, over the grass too. The units that don't fit
// there go to the closest tiles. If the goal is an enemy's tile, or next to one, they go to the
// tiles next to that enemy army instead, to take part in the fight.
func (a *Army) moveToGoal(route, ground *Route) {
	crowd := a.leader.crowd
	posts := a.battlePosts(crowd, crowd.foesAt(a.goal), route, ground, (*Unit).stopToward)
	speed := a.speed()
	// coming is the space that units take up on their tile once they get there.
	var coming [tilesPerLayer]float64
	for _, u := range a.units {
		place, ok := posts[u]
		if !ok {
			place = u.placeAt(a.goal, ground, &coming)
			if ground.To(place).stepsFrom(u.to) != unreachable {
				place = u.stopToward(place, route, ground)
			}
		}
		u.walk(ground.To(place), speed)
	}
}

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

// placeAt returns the tile closest to goal that the unit can get to and that has room next to
// the units in coming, and adds the unit to those.
func (u *Unit) placeAt(goal image.Point, ground *Route, coming *[tilesPerLayer]float64) image.Point {
	full := u.fullTiles(true)
	if u.crowd != nil {
		for i, used := range u.crowd.used(&u.Entity, true) {
			full[i] = full[i] || used+coming[i]+u.Size.space() > u.crowd.board.tiles[i].Capacity
		}
	}
	place := nearestTile(goal, image.Point{}, u.reachable(ground), nil, full)
	// Those who are standing there already count as used for the others.
	if onMap(place) && (u.moving || u.to != place) {
		coming[tileIndex(place)] += u.Size.space()
	}
	return place
}

// stopToward returns where the unit goes in this main phase to get to goal in the end. If goal
// is too far, it is a sprite path tile, as for waitingTile. But if no path tile in reach is any
// closer, the unit sets off over the grass at the start of the main phase, and stops wherever
// it gets. Otherwise it would never get to tiles far from the path.
func (u *Unit) stopToward(goal image.Point, path, ground *Route) image.Point {
	if u.inReach(goal, ground) {
		return goal
	}
	stop, toGoal := u.waitingTile(goal, path, ground), ground.To(goal)
	if left := toGoal.stepsFrom(stop); left != unreachable && left < toGoal.stepsFrom(u.to) {
		return stop
	}
	if path.Blocked(u.to) || u.tilesLeft >= tilesPerTurn(u.army.speed()) {
		return goal
	}
	return stop
}
