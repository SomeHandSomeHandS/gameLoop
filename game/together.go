package game

import (
	"image"
	"slices"
)

// moveTogether moves units one tick toward their places, in formation: they all start on a tile
// at the same time and walk at the same speed. Those who are closer to their place wait for
// those who are further back, so that everyone gets there at the same time. Units without a
// place finish the step they are in. It reports whether nobody can go on.
func (a *Army) moveTogether(units []*Unit, places map[*Unit]image.Point, path *Route, speed float64) bool {
	stuck, between, close := true, false, true
	goals := map[*Unit]image.Point{}
	for _, u := range units {
		u.turnBack(path)
		between = between || !u.arrived()
		goals[u] = u.to
		if place, ok := places[u]; ok {
			goals[u] = place
		}
	}
	ways := a.ways(units, goals, path)
	for _, u := range units {
		close = close && ways[u].stepsOut(u.from) <= 1
	}
	if a.attached() && a.leader.moving && close {
		// Keep pace on the last tile, so that a faster army runs steadily
		// instead of stopping at every tile to wait for the leader.
		speed = min(speed, a.leader.Speed)
	}
	if !between {
		stuck = a.setOff(units, ways)
	}
	for _, u := range units {
		if !u.arrived() {
			u.stepOn(speed)
			stuck = false
		}
	}
	return stuck
}

// ways returns the way of each unit to its place, around the tiles that are full of those who
// have already got to theirs. If those leave no way, it leads through them.
func (a *Army) ways(units []*Unit, places map[*Unit]image.Point, path *Route) map[*Unit]*Route {
	var there [tilesPerLayer]float64
	if c := a.leader.crowd; c != nil {
		there = c.usedBy(func(m occupant) bool {
			u, ok := m.(*Unit)
			return ok && slices.Contains(units, u) && u.arrived() && u.to == places[u]
		})
	}
	ways := map[*Unit]*Route{}
	for _, u := range units {
		var full [tilesPerLayer]bool
		for i, used := range there {
			full[i] = used > 0 && tileAt(i) != u.to && used+u.Size.space() > a.leader.crowd.board.tiles[i].Capacity
		}
		ways[u] = path.avoiding(full).To(places[u])
		if ways[u].stepsOut(u.to) == unreachable {
			ways[u] = path.To(places[u])
		}
	}
	return ways
}

// setOff starts the next step of units that all stand on a tile. ways lead to their places.
// Only those with the longest way left go. If all of them are in front of a full tile, the ones
// with the next longest way go, to make room. It reports whether nobody can go on,
// not even in the next main phase.
func (a *Army) setOff(units []*Unit, ways map[*Unit]*Route) bool {
	var leaving []*Unit
	left := map[*Unit]int{}
	for _, u := range units {
		u.from, u.moving = u.to, false
		if left[u] = ways[u].stepsOut(u.to); left[u] > 0 {
			leaving = append(leaving, u)
		}
	}
	slices.SortStableFunc(leaving, func(u, v *Unit) int { return left[v] - left[u] })
	_, largest := a.spaces()
	crowded := a.fullFor(largest, func(occupant) bool { return true })

	for len(leaving) > 0 {
		most := left[leaving[0]]
		rest := slices.IndexFunc(leaving, func(u *Unit) bool { return left[u] < most })
		if rest < 0 {
			rest = len(leaving)
		}
		last := leaving[:rest]
		leaving = leaving[rest:]
		if slices.ContainsFunc(last, func(u *Unit) bool { return u.tilesLeft < 1 }) {
			// Without the ones that are out of tiles for this turn, nobody goes on.
			return a.settled
		}
		gone := false
		for _, u := range last {
			if dir, ok := u.stepAlong(ways[u]); ok {
				u.setOff(dir)
				gone = true
			}
		}
		if !gone {
			continue
		}
		// Nobody can walk onto a full tile until those on it are gone. They keep one tile
		// ahead, or the army would stop at every other step.
		for _, u := range leaving {
			if dir, ok := u.stepAlong(ways[u]); ok && left[u] == most-1 && crowded[tileIndex(u.to)] && u.tilesLeft >= 1 {
				u.setOff(dir)
			}
		}
		return false
	}
	return true
}

// stepAlong returns the direction of a step that brings the unit closer to the end of way, onto a
// tile with room for it. If there are several, it keeps to its heading. It returns false if there
// is none.
func (u *Unit) stepAlong(way *Route) (Dir, bool) {
	left := way.stepsOut(u.to)
	for _, dir := range []Dir{u.heading, DirUp, DirRight, DirDown, DirLeft} {
		if p := u.to.Add(dirSteps[dir]); left > 0 && way.stepsFrom(p) == left-1 && u.fits(p) {
			return dir, true
		}
	}
	return 0, false
}

// spaces returns the least and the most space that any of the units takes up.
func (a *Army) spaces() (least, most float64) {
	for i, u := range a.units {
		space := u.Size.space()
		if i == 0 {
			least = space
		}
		least, most = min(least, space), max(most, space)
	}
	return least, most
}

// fullFor reports for each tile whether those that counts picks leave less than space on it.
func (a *Army) fullFor(space float64, counts func(occupant) bool) [tilesPerLayer]bool {
	var full [tilesPerLayer]bool
	if c := a.leader.crowd; c != nil {
		for i, used := range c.usedBy(counts) {
			full[i] = used+space > c.board.tiles[i].Capacity
		}
	}
	return full
}

// passable returns route without the tiles that the army can't get past: those that enemies
// hold, or that are full of units outside the army that stay there.
func (a *Army) passable(route *Route) *Route {
	smallest, _ := a.spaces()
	full := a.fullFor(smallest, func(m occupant) bool {
		u, ok := m.(*Unit)
		return ok && u.army != a && u.staysPut()
	})
	if a.leader.crowd != nil {
		for _, e := range a.leader.crowd.enemies() {
			for _, p := range e.occupied() {
				full[tileIndex(p)] = true
			}
		}
	}
	return route.avoiding(full)
}

// reach returns a route on which every tile that someone in the army can walk to has a way.
// The tiles next to them are included in case their own was just blocked.
func (a *Army) reach(path *Route) *Route {
	var from []image.Point
	for _, u := range a.units {
		from = append(from, u.to)
		if path.Blocked(u.to) {
			for _, step := range dirSteps {
				from = append(from, u.to.Add(step))
			}
		}
	}
	return path.To(from...)
}

// closestTo returns the tile closest to p that reach has a way to. Of tiles equally close, it is
// the one with the shortest way. It returns false if there is none.
func closestTo(p image.Point, reach *Route) (image.Point, bool) {
	best, bestDistance, found := p, 0, false
	for i, steps := range reach.steps {
		if steps == unreachable {
			continue
		}
		q := tileAt(i)
		d := q.Sub(p)
		distance := d.X*d.X + d.Y*d.Y
		if !found || distance < bestDistance || distance == bestDistance && steps < reach.stepsFrom(best) {
			best, bestDistance, found = q, distance, true
		}
	}
	return best, found
}

// nearestEnd returns where on path the army marches to: the closest end point of route, or as close
// to one as it can get. It returns false if there is no way to any.
func (a *Army) nearestEnd(route, path *Route) (image.Point, bool) {
	reach := a.reach(path)
	best, found := image.Point{}, false
	for i, steps := range reach.steps {
		p := tileAt(i)
		if steps == unreachable || route.steps[i] == unreachable {
			continue
		}
		d := route.steps[i] - route.stepsFrom(best)
		if !found || d < 0 || d == 0 && steps < reach.stepsFrom(best) {
			best, found = p, true
		}
	}
	return best, found
}

// roomFor returns how much space is left on each tile for units of the army, next to everyone
// else who stays there, and those of the army who are not in units.
func (a *Army) roomFor(units []*Unit) [tilesPerLayer]float64 {
	var room [tilesPerLayer]float64
	c := a.leader.crowd
	if c == nil {
		for i := range room {
			room[i] = defaultCapacity
		}
		return room
	}
	used := c.usedBy(func(m occupant) bool {
		u, ok := m.(*Unit)
		if ok && u.army == a {
			return !slices.Contains(units, u)
		}
		return !ok || u.staysPut()
	})
	for i := range room {
		room[i] = c.board.tiles[i].Capacity - used[i]
	}
	return room
}

// plan is where the units of an army go. They keep it as long as they can, so that they don't
// trade places back and forth.
type plan struct {
	// goal is the tile to gather on, or where a line starts, and dir is where the line heads.
	goal   image.Point
	dir    Dir
	units  []*Unit
	places map[*Unit]image.Point
	// left is how many steps all units together were from goal when they last blocked each
	// other's way, or -1 if they never did.
	left int
}

// planFor returns the plan for units to get to goal. It is the current one if that still works,
// and otherwise has the places that arrange returns.
func (a *Army) planFor(units []*Unit, goal image.Point, dir Dir, path *Route, arrange func() map[*Unit]image.Point) *plan {
	p := a.plan
	if p == nil || p.goal != goal || p.dir != dir || !slices.Equal(p.units, units) {
		a.plan = &plan{goal: goal, dir: dir, units: units, places: arrange(), left: -1}
	} else if !a.canKeep(p, path) {
		p.places = arrange()
	}
	return a.plan
}

// canKeep reports whether all places in the plan are still open, with room for everyone.
func (a *Army) canKeep(p *plan, path *Route) bool {
	room := a.roomFor(p.units)
	for u, place := range p.places {
		room[tileIndex(place)] -= u.Size.space()
		if path.Blocked(place) && place != u.to || room[tileIndex(place)] < 0 {
			return false
		}
	}
	return true
}

// improve changes the plan to better, which has new places for the units by where they stand now.
// This is for when nobody can go on. It returns false if there is nothing to gain from it.
func (p *plan) improve(better map[*Unit]image.Point, path *Route) bool {
	way := path.To(p.goal)
	left, then, there := 0, 0, true
	for _, u := range p.units {
		left += max(way.stepsOut(u.to), 0)
		if place, ok := better[u]; ok {
			then += max(way.stepsOut(place), 0)
		} else {
			then += max(way.stepsOut(u.to), 0)
		}
		place, ok := p.places[u]
		there = there && (!ok || u.to == place)
	}
	switch {
	case there && then < left:
		// Room has opened up closer to the goal.
		p.left = -1
	case !there && (p.left < 0 || left < p.left):
		// They are in each other's way.
		p.left = left
	default:
		return false
	}
	p.places = better
	return true
}

// byDistance returns units with the closest to p along path first.
func byDistance(units []*Unit, p image.Point, path *Route) []*Unit {
	way := path.To(p)
	left := map[*Unit]int{}
	for _, u := range units {
		left[u] = way.stepsOut(u.to)
		if left[u] == unreachable {
			left[u] = tilesPerLayer
		}
	}
	sorted := slices.Clone(units)
	slices.SortStableFunc(sorted, func(u, v *Unit) int { return left[u] - left[v] })
	return sorted
}

// gather returns places for units on goal, or as close to it as there is room.
func (a *Army) gather(units []*Unit, goal image.Point, path *Route) map[*Unit]image.Point {
	places := map[*Unit]image.Point{}
	room := a.roomFor(units)
	a.fill(byDistance(units, goal, path), goal, path, &room, places)
	return places
}

// fill gives each of units, in this order, the closest place to goal that has room for it. Of places
// equally close to goal, it is the one closest to the unit.
func (a *Army) fill(units []*Unit, goal image.Point, path *Route, room *[tilesPerLayer]float64, places map[*Unit]image.Point) {
	fromGoal := path.To(goal)
	for _, u := range units {
		fromUnit := path.To(u.to)
		best := -1
		for i, steps := range fromGoal.steps {
			if steps == unreachable || room[i] < u.Size.space() {
				continue
			}
			if best < 0 || steps < fromGoal.steps[best] ||
				steps == fromGoal.steps[best] && fromUnit.steps[i] < fromUnit.steps[best] {
				best = i
			}
		}
		if best >= 0 {
			room[best] -= u.Size.space()
			places[u] = tileAt(best)
		}
	}
}

// lineStart returns the tile on which the army lines up from: the leader's, or the closest one to
// that if the leader is off the path, or somewhere that the army can't get to. The line heads for
// dir. It returns false if there is none.
func (a *Army) lineStart(path *Route) (start image.Point, dir Dir, ok bool) {
	dir = a.leader.heading
	if a.command == CommandFollowBehind {
		dir = dir.opposite()
	}
	start, ok = closestTo(a.leader.tile(), a.reach(path))
	return start, dir, ok
}

// lineUp returns places for units in a line along the path, one on each tile, that heads for dir from
// start. The leader's own tile is left out. Units that the line has no tile for stand close to start.
func (a *Army) lineUp(units []*Unit, start image.Point, dir Dir, path *Route) map[*Unit]image.Point {
	places := map[*Unit]image.Point{}
	if len(units) == 0 {
		return places
	}
	reach := a.reach(path)
	room := a.roomFor(units)
	_, largest := a.spaces()

	var line []image.Point
	passed := map[image.Point]bool{}
	for p := start; ; p = p.Add(dirSteps[dir]) {
		passed[p] = true
		if p != a.leader.tile() && room[tileIndex(p)] >= largest {
			line = append(line, p)
			room[tileIndex(p)] -= largest
		}
		if len(line) == len(units) {
			break
		}
		next, ok := lineOn(p, dir, p == start, reach, passed)
		if !ok {
			break
		}
		dir = next
	}

	sorted := byDistance(units, start, path)
	inLine, rest := sorted[:len(line)], sorted[len(line):]
	if longestWay(inLine, line, path) > longestWay(inLine, backwards(line), path) {
		// The army is on the other side of the leader. The first ones go the furthest, so that
		// it passes the leader in formation.
		line = backwards(line)
	}
	for i, u := range inLine {
		places[u] = line[i]
	}
	if len(rest) > 0 {
		if start == a.leader.tile() {
			room[tileIndex(start)] = 0
		}
		a.fill(rest, start, path, &room, places)
	}
	return places
}

// lineOn returns the direction in which a line heading for dir goes on from p, over tiles that
// reach has a way to and that it hasn't passed: straight on if it can, or else to the side that is
// closest to the army. Only with turnAround it can go back. It returns false if the line ends at p.
func lineOn(p image.Point, dir Dir, turnAround bool, reach *Route, passed map[image.Point]bool) (Dir, bool) {
	open := func(d Dir) bool {
		q := p.Add(dirSteps[d])
		return !passed[q] && reach.stepsFrom(q) != unreachable
	}
	left, right := (dir+3)%4, (dir+1)%4
	if open(left) && open(right) && reach.stepsFrom(p.Add(dirSteps[right])) < reach.stepsFrom(p.Add(dirSteps[left])) {
		left, right = right, left
	}
	options := []Dir{dir, left, right}
	if turnAround {
		options = append(options, dir.opposite())
	}
	for _, d := range options {
		if open(d) {
			return d, true
		}
	}
	return dir, false
}

func backwards(line []image.Point) []image.Point {
	line = slices.Clone(line)
	slices.Reverse(line)
	return line
}

// longestWay returns the most steps that any of units has to its place, which are in the same
// order.
func longestWay(units []*Unit, places []image.Point, path *Route) int {
	longest := 0
	for i, u := range units {
		longest = max(longest, path.To(places[i]).stepsOut(u.to))
	}
	return longest
}
