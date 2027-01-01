package game

import (
	"fmt"
	"image"
	"slices"
)

// recruitRange is how close a unit's feet have to be to the adventurer's to be
// recruited, in screen pixels.
const recruitRange = 4 * tileSize

// armySpace is how much space the units of an army can take up together, so that all of them fit on
// one tile.
const armySpace = defaultCapacity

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
	// units are in the order of their positions, so the first one is at the front. New ones
	// join at the end, and Adventurer.Rotate changes who is where.
	units []*Unit
	// turns is how many places the units still have to rotate to the right, or to the left if it is negative.
	turns   int
	command Command
	// goal is where CommandMove sends the army.
	goal image.Point

	// settled is whether the army had nowhere left to go when it last could move.
	settled bool
	// behind is a unit of another army that this one waits for to go on, or nil.
	behind *Unit
	plan   *plan

	// reinforcing is whether the army takes in units from armies next to it in the main phase, and
	// reinforced whether any have come in this one.
	reinforcing, reinforced bool
	// swapWith is the army to swap the front unit with in the second main phase, or nil.
	swapWith *Army
}

// attached reports whether the army follows its adventurer or is catching up with it.
func (a *Army) attached() bool {
	return a.command.follows()
}

func (a *Army) name() string {
	return fmt.Sprintf("Army %d", a.number)
}

// lines tells about the army in the panel. route is the way to the level's end points.
func (a *Army) lines(route *Route) []string {
	var status string
	pursuit, _ := a.pursuit(route)
	switch {
	case !a.attached() && a.command == CommandMove:
		status = fmt.Sprintf("Detached, move to %d, %d", a.goal.X, a.goal.Y)
	case !a.attached():
		status = fmt.Sprintf("Detached, %v", a.command)
	case pursuit == pursuitCutOff:
		status = "Attached, can't get there"
	case pursuit == pursuitCatchingUp:
		status = "Attached, catching up"
	default:
		status = "Attached, following"
	}
	size := fmt.Sprint(len(a.units))
	if spaceOf(a.units) >= armySpace {
		size += " (full)"
	}
	return []string{fmt.Sprintf("%s: %s, weight %.2f", a.name(), size, a.weight()), status}
}

// rosterLines is how many units the panel has room for.
const rosterLines = 3

// roster lists the units with their positions in the panel, and their health.
func (a *Army) roster() []string {
	var lines []string
	for i, u := range a.units {
		if left := len(a.units) - i; i == rosterLines-1 && left > 1 {
			return append(lines, fmt.Sprintf("+%d more", left))
		}
		line := fmt.Sprintf("%d %.7s %d/%d", i+1, u.Name, u.healthLeft(), u.Health)
		if i == 0 {
			line += " front"
		}
		lines = append(lines, line)
	}
	return lines
}

// rotate has the units change places by as many turns as were ordered. In a triangle with position 1 at
// the top, a turn to the right is clockwise: the unit in position 1 goes to 3, and 2 comes to the front.
func (a *Army) rotate() {
	if n := len(a.units); n > 1 {
		first := ((a.turns % n) + n) % n
		// The plan still has the old slice.
		a.units = slices.Concat(a.units[first:], a.units[:first])
	}
	a.turns = 0
}

// weight returns what all the units weigh together, without the adventurer.
func (a *Army) weight() float64 {
	total := 0.0
	for _, u := range a.units {
		total += u.Weight
	}
	return total
}

// hasRoomFor reports whether the army still fits on one tile with u.
func (a *Army) hasRoomFor(u *Unit) bool {
	return spaceOf(a.units)+u.Size.space() <= armySpace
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

// update moves the army one tick, following its command. route is the way to the level's end
// points over the sprite path, which the units never leave.
func (a *Army) update(route *Route) {
	path := a.passable(route)
	var foes []*Enemy
	var goal image.Point
	going := false
	speed := a.speed()
	switch a.command {
	case CommandFollowBehind, CommandFollowInFront:
		// Once the leader stops next to an enemy, the army takes part in the fight.
		if !a.leader.moving {
			foes = a.leader.crowd.foesNextTo([]occupant{a.leader})
		}
	case CommandMarch:
		// The first ones at the end of the route bring the others into the fight.
		var arrived []occupant
		for _, u := range a.units {
			if route.stepsFrom(u.to) == 0 {
				arrived = append(arrived, u)
			}
		}
		foes = a.leader.crowd.foesNextTo(arrived)
		goal, going = a.nearestEnd(route, path)
	case CommandMove:
		foes = a.leader.crowd.foesAt(a.goal)
		goal, going = closestTo(a.goal, a.reach(path))
	}

	// Those who can get to a fight in this main phase go there on their own. Everyone else who
	// can move stays in formation.
	posts := a.battlePosts(a.leader.crowd, foes, path)
	var units []*Unit
	fighting := false
	for _, u := range a.units {
		if post, ok := posts[u]; ok {
			u.walk(path.To(post), speed)
			fighting = fighting || u.moving
		} else if !u.waiting {
			units = append(units, u)
		}
	}
	if a.attached() {
		goal, _, going = a.besideLeader(units, path)
	}
	if !going {
		// They only finish the step they are in.
		a.settled = a.moveTogether(units, nil, path, speed) && !fighting
		return
	}
	plan := a.planFor(units, goal, path)
	stuck := a.moveTogether(units, plan.places, path, speed)
	if stuck && plan.improve(a.gather(units, goal, path), path) {
		stuck = false
	}
	a.settled = stuck && !fighting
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

// battlePosts returns the path tiles next to foes where units go to take part in the fight. In
// the order of their positions, each gets the tile with the fewest others of the army, and
// of those the closest. It leaves out units without room, or without the tiles or time left to
// get to one in this main phase.
func (a *Army) battlePosts(crowd *Crowd, foes []*Enemy, path *Route) map[*Unit]image.Point {
	if len(foes) == 0 {
		return nil
	}

	posts := map[*Unit]image.Point{}
	var sent [tilesPerLayer]int
	// coming is the space that units take up on their tile once they get there.
	var coming [tilesPerLayer]float64
	for _, u := range a.units {
		ways := u.around(path)
		there, closed := crowd.used(&u.Entity, true), u.closedTiles(true)
		best, bestSteps := -1, 0
		for i := range tilesPerLayer {
			p := tileAt(i)
			steps := ways.stepsFrom(p)
			if steps == unreachable || float64(steps) > u.tilesLeft || closed[i] && p != u.to ||
				there[i]+coming[i]+u.Size.space() > crowd.board.tiles[i].Capacity ||
				!slices.ContainsFunc(foes, func(e *Enemy) bool { return e.touches(p) }) {
				continue
			}
			if best < 0 || sent[i] < sent[best] || sent[i] == sent[best] && steps < bestSteps {
				best, bestSteps = i, steps
			}
		}
		if best < 0 {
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

// around returns the ways from the unit's tile along path, going around tiles that are full or that
// another army holds.
func (u *Unit) around(path *Route) *Route {
	closed := u.closedTiles(true)
	closed[tileIndex(u.to)] = false
	return path.avoiding(closed).To(u.to)
}
