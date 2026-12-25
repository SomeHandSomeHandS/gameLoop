package game

import (
	"fmt"
	"image"
	"math"
	"slices"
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
	// CommandMove is only given with a tile to go to; see Adventurer.Move.
	CommandMove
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
	case CommandMove:
		return "move"
	}
	return fmt.Sprintf("Command(%d)", int(c))
}

// follows reports whether an army with this command goes where its adventurer goes.
func (c Command) follows() bool {
	return c == CommandFollowBehind || c == CommandFollowInFront
}

// Army is units that an adventurer has recruited. It is attached to the adventurer while it
// has a command to follow it, also when it is still catching up, and detached otherwise.
type Army struct {
	leader *Adventurer
	// number tells the adventurer's armies apart, counted from 1.
	number int
	// units are in the order they were recruited, which is also their order in
	// line, starting next to the adventurer.
	units   []*Unit
	command Command
	// goal is where CommandMove sends the army.
	goal image.Point
}

// attached reports whether the army follows its adventurer or is catching up with it.
func (a *Army) attached() bool {
	return a.command.follows()
}

// caughtUp reports whether every unit is about as close to the adventurer as in line.
func (a *Army) caughtUp() bool {
	center := a.leader.tile()
	return !slices.ContainsFunc(a.units, func(u *Unit) bool {
		return tilesApart(u.to, center) > len(a.units)+1
	})
}

func (a *Army) name() string {
	return fmt.Sprintf("Army %d", a.number)
}

// lines tells about the army in the panel.
func (a *Army) lines() []string {
	var status string
	switch {
	case !a.attached() && a.command == CommandMove:
		status = fmt.Sprintf("Detached, move to %d, %d", a.goal.X, a.goal.Y)
	case !a.attached():
		status = fmt.Sprintf("Detached, %v", a.command)
	case a.caughtUp():
		status = "Attached, following"
	default:
		status = "Attached, catching up"
	}
	return []string{fmt.Sprintf("%s: %d, weight %.2f", a.name(), len(a.units), a.weight()), status}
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
func (a *Army) update(route, ground *Route) {
	leader := a.leader
	switch a.command {
	case CommandFollowBehind:
		a.follow(leader, route, ground, -1)
	case CommandFollowInFront:
		a.follow(leader, route, ground, 1)
	case CommandStop:
		for _, u := range a.units {
			// This finishes the step it is in, as it can be told to stop between two tiles.
			u.walk(ground.To(u.to), a.speed())
		}
	case CommandMove:
		a.moveToGoal(route, ground)
	case CommandMarch:
		// The first ones at the end of the route bring the others into the fight.
		var arrived []occupant
		for _, u := range a.units {
			if route.stepsFrom(u.to) == 0 {
				arrived = append(arrived, u)
			}
		}
		posts := a.battlePosts(leader.crowd, leader.crowd.foesNextTo(arrived), route, ground, (*Unit).waitingTile)
		speed := a.speed()
		for _, u := range a.units {
			if post, ok := posts[u]; ok {
				u.walk(ground.To(post), speed)
			} else if route.Blocked(u.from) && route.Blocked(u.to) {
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
//
// Once the leader stops next to an enemy, the units go to the tiles next to that enemy army
// instead, to take part in the fight.
func (a *Army) follow(leader *Adventurer, route, ground *Route, side int) {
	center := leader.tile()
	toSide := dirSteps[leader.heading].Mul(side)
	taken := map[image.Point]bool{center: true}
	armySpeed := a.speed()
	var foes []*Enemy
	if !leader.moving {
		foes = leader.crowd.foesNextTo([]occupant{leader})
	}
	posts := a.battlePosts(leader.crowd, foes, route, ground, (*Unit).waitingTile)
	for i, u := range a.units {
		if post, ok := posts[u]; ok {
			u.walk(ground.To(post), armySpeed)
			continue
		}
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

// foesNextTo returns everyone in the enemy armies that one of these entities is next to.
func (c *Crowd) foesNextTo(friends []occupant) []*Enemy {
	if c == nil || len(friends) == 0 {
		return nil
	}
	var foes []*Enemy
	for _, army := range enemyArmies(c.enemies()) {
		near := slices.ContainsFunc(army, func(e ranked) bool {
			return slices.ContainsFunc(friends, func(f occupant) bool { return facing(ranked{occupant: f}, e) })
		})
		if near {
			for _, e := range army {
				foes = append(foes, e.occupant.(*Enemy))
			}
		}
	}
	return foes
}

// battlePosts returns the tiles next to foes where units go to take part in the fight. In
// the order of their positions, each gets the tile with the fewest others of the army, and
// of those the closest. A unit without the tiles or time left to get to one goes as close
// as it can on route, the sprite path, to try again in the next main phase; stop picks the
// tile for that. If there is no room for a unit at all, it is left out.
func (a *Army) battlePosts(crowd *Crowd, foes []*Enemy, route, ground *Route, stop func(u *Unit, goal image.Point, path, ground *Route) image.Point) map[*Unit]image.Point {
	if len(foes) == 0 {
		return nil
	}

	posts := map[*Unit]image.Point{}
	var sent [tilesPerLayer]int
	// coming is the space that units take up on their tile once they get there.
	var coming [tilesPerLayer]float64
	for _, u := range a.units {
		ways := u.around(ground)
		there := crowd.used(&u.Entity, true)
		best, bestSteps := -1, 0
		closest, closestSteps := -1, 0
		for i := range tilesPerLayer {
			p := tileAt(i)
			steps := ways.stepsFrom(p)
			if steps == unreachable ||
				there[i]+coming[i]+u.Size.space() > crowd.board.tiles[i].Capacity ||
				!slices.ContainsFunc(foes, func(e *Enemy) bool { return e.touches(p) }) {
				continue
			}
			if closest < 0 || steps < closestSteps {
				closest, closestSteps = i, steps
			}
			if float64(steps) > u.tilesLeft {
				continue
			}
			if best < 0 || sent[i] < sent[best] || sent[i] == sent[best] && steps < bestSteps {
				best, bestSteps = i, steps
			}
		}
		if closest < 0 {
			continue
		}
		if best < 0 {
			posts[u] = stop(u, tileAt(closest), route, ground)
			continue
		}
		posts[u] = tileAt(best)
		sent[best]++
		if u.moving || u.to != posts[u] {
			coming[best] += u.Size.space()
		}
	}
	return posts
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
