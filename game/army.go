package game

import (
	"fmt"
	"image"
	"math"
)

// recruitRange is how close a unit's feet have to be to the adventurer's to be
// recruited, in screen pixels.
const recruitRange = 4 * tileSize

// Command is what an adventurer has told its army to do.
type Command int

// An army follows behind its adventurer until told otherwise.
const (
	CommandFollowBehind Command = iota
	CommandFollowInFront
	CommandStop
	CommandMarch
)

func (c Command) String() string {
	switch c {
	case CommandFollowBehind:
		return "follow behind"
	case CommandFollowInFront:
		return "follow in front"
	case CommandStop:
		return "stop"
	case CommandMarch:
		return "march to the end"
	}
	return fmt.Sprintf("Command(%d)", int(c))
}

// Army is the units that one adventurer has recruited.
type Army struct {
	// units are in the order they were recruited, which is also their order in
	// line, starting next to the adventurer.
	units   []*Unit
	command Command
}

func (a *Army) String() string {
	if len(a.units) == 0 {
		return "Army: none"
	}
	return fmt.Sprintf("Army: %d, %v\nWeight: %.2f", len(a.units), a.command, a.weight())
}

// weight returns what all the units weigh together, without the adventurer.
func (a *Army) weight() float64 {
	total := 0.0
	for _, u := range a.units {
		total += u.Weight
	}
	return total
}

// speed returns the speed of the slowest unit, which the whole army moves at to
// stay together. An army without units has speed 0.
func (a *Army) speed() float64 {
	if len(a.units) == 0 {
		return 0
	}
	slowest := a.units[0].Speed
	for _, u := range a.units[1:] {
		slowest = min(slowest, u.Speed)
	}
	return slowest
}

// update moves every unit one tick, following the command. route is the way to
// the level's end points, and ground is where units can follow.
func (a *Army) update(leader *Adventurer, route, ground *Route) {
	switch a.command {
	case CommandFollowBehind:
		a.follow(leader, route, ground, -1)
	case CommandFollowInFront:
		a.follow(leader, route, ground, 1)
	case CommandStop:
		for _, u := range a.units {
			u.Halt()
		}
	case CommandMarch:
		speed := a.speed()
		for _, u := range a.units {
			if route.Blocked(u.from) && route.Blocked(u.to) {
				// It followed the leader off the sprite path.
				u.walk(route.joining(ground), speed)
			} else {
				u.walk(route, speed)
			}
		}
	}
}

// follow lines the units up from the leader, one tile apart. side is 1 for the
// way the leader is heading and -1 for the opposite way. A unit without enough tiles
// left to get to its place goes to a tile on route, the sprite path, instead.
func (a *Army) follow(leader *Adventurer, route, ground *Route, side int) {
	center := leader.lineStart()
	toSide := dirSteps[leader.heading].Mul(side)
	taken := map[image.Point]bool{center: true}
	armySpeed := a.speed()
	for i, u := range a.units {
		place := center.Add(toSide.Mul(i + 1))
		goal := nearestTile(place, toSide, u.reachable(ground), taken, u.fullTiles(true))
		taken[goal] = true

		toGoal := ground.To(goal)
		if toGoal.stepsFrom(u.to) != unreachable && !u.inReach(goal, ground) {
			toGoal = ground.To(u.waitingTile(goal, route, ground))
		}
		speed := armySpeed
		if leader.moving && toGoal.stepsFrom(u.from) <= 1 {
			// Keep pace on the last tile, so that a faster army runs steadily
			// instead of stopping at every tile to wait for the leader.
			speed = min(speed, leader.Speed)
		}
		u.walk(toGoal, speed)
	}
}

// around returns the ways from the unit's tile over ground, going around full tiles.
func (u *Unit) around(ground *Route) *Route {
	full := u.fullTiles(true)
	full[tileIndex(u.to)] = false
	return ground.avoiding(full).To(u.to)
}

// inReach reports whether the unit has enough tiles left in this main phase to get to p.
func (u *Unit) inReach(p image.Point, ground *Route) bool {
	steps := u.around(ground).stepsFrom(p)
	return steps != unreachable && float64(steps) <= u.tilesLeft
}

// waitingTile returns where the unit waits for the next main phase when it can't get to
// goal in this one: of the sprite path tiles in reach, the closest to goal. If there are
// none, it is the closest sprite path tile to the unit.
func (u *Unit) waitingTile(goal image.Point, path, ground *Route) image.Point {
	fromUnit, toGoal := u.around(ground), ground.To(goal)
	best, bestSteps := u.to, math.MaxInt
	nearest, nearestSteps := u.to, math.MaxInt
	for i := range tilesPerLayer {
		p := tileAt(i)
		steps := fromUnit.stepsFrom(p)
		if path.Blocked(p) || steps == unreachable {
			continue
		}
		if steps < nearestSteps {
			nearest, nearestSteps = p, steps
		}
		// Of tiles equally close to goal, take the one with the shortest way.
		left := toGoal.stepsFrom(p)
		if float64(steps) <= u.tilesLeft && left != unreachable &&
			(left < bestSteps || left == bestSteps && steps < fromUnit.stepsFrom(best)) {
			best, bestSteps = p, left
		}
	}
	if bestSteps == math.MaxInt {
		return nearest
	}
	return best
}

// nearestTile returns the tile closest to place that reachable has a way to and
// that isn't taken or full, as the line can run into a house or off the map. Among
// equally close tiles it picks the one furthest toward toSide. If there is none, it
// returns place.
func nearestTile(place, toSide image.Point, reachable *Route, taken map[image.Point]bool, full [tilesPerLayer]bool) image.Point {
	best, bestDistance, bestSide := place, math.MaxInt, 0
	for i := range tilesPerLayer {
		p := tileAt(i)
		if taken[p] || full[i] || reachable.stepsFrom(p) == unreachable {
			continue
		}
		d := p.Sub(place)
		distance := max(d.X, -d.X) + max(d.Y, -d.Y)
		side := d.X*toSide.X + d.Y*toSide.Y
		if distance < bestDistance || distance == bestDistance && side > bestSide {
			best, bestDistance, bestSide = p, distance, side
		}
	}
	return best
}
