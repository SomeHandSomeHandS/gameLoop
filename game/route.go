package game

import "image"

const (
	// mapWidth and mapHeight are how many tiles the largest map can have. Smaller maps use the
	// top left part of it.
	mapWidth  = 30
	mapHeight = 45

	tilesPerLayer = mapWidth * mapHeight

	// unreachable marks a tile that has no way to any end point.
	unreachable = -1
)

// dirSteps is the tile offset for one step in each direction.
var dirSteps = map[Dir]image.Point{
	DirUp:    {X: 0, Y: -1},
	DirRight: {X: 1, Y: 0},
	DirDown:  {X: 0, Y: 1},
	DirLeft:  {X: -1, Y: 0},
}

// Route knows the shortest way from every tile to its nearest end point, moving
// up, down, left and right over open tiles and around blocked ones. All units heading for the
// end points share one Route, so changing it redirects every one of them at their
// next tile.
type Route struct {
	ends    []image.Point
	blocked [tilesPerLayer]bool
	// steps is the number of steps from each tile to the nearest end point, or
	// unreachable.
	steps [tilesPerLayer]int
}

// NewRoute works out the routes for a level.
func NewRoute(level *Level) *Route {
	r := &Route{ends: level.Ends}
	for i := range r.blocked {
		r.blocked[i] = !level.board.SpritePath(tileAt(i))
	}
	r.recalculate()
	return r
}

// SetBlocked blocks or opens a tile and reroutes. Tiles off the map are ignored.
func (r *Route) SetBlocked(p image.Point, blocked bool) {
	if !onMap(p) {
		return
	}
	r.blocked[tileIndex(p)] = blocked
	r.recalculate()
}

// Blocked reports whether units have to go around p. Tiles that were not
// open to begin with are blocked, and so is everything off the map.
func (r *Route) Blocked(p image.Point) bool {
	return !onMap(p) || r.blocked[tileIndex(p)]
}

// SetEnds replaces the end points and reroutes. Ends that are off the map or
// blocked can't be reached, so units ignore them.
func (r *Route) SetEnds(ends []image.Point) {
	r.ends = ends
	r.recalculate()
}

// To returns the way to other tiles, around the same blocked tiles.
func (r *Route) To(ends ...image.Point) *Route {
	to := *r
	to.SetEnds(ends)
	return &to
}

// avoiding returns the way to the same end points around more tiles.
func (r *Route) avoiding(tiles [tilesPerLayer]bool) *Route {
	around := *r
	for i, avoid := range tiles {
		around.blocked[i] = around.blocked[i] || avoid
	}
	around.recalculate()
	return &around
}

// Next returns the direction to walk from p. Where several ways are equally
// short it keeps to heading, so units don't zigzag. It returns false at an end
// point, or if no end point can be reached.
//
// A unit whose own tile has just been blocked is still shown the way out.
func (r *Route) Next(p image.Point, heading Dir) (Dir, bool) {
	if r.stepsFrom(p) == 0 {
		return 0, false
	}

	best, bestSteps := heading, r.stepsFrom(p.Add(dirSteps[heading]))
	for dir := DirUp; dir <= DirLeft; dir++ {
		steps := r.stepsFrom(p.Add(dirSteps[dir]))
		if steps != unreachable && (bestSteps == unreachable || steps < bestSteps) {
			best, bestSteps = dir, steps
		}
	}
	return best, bestSteps != unreachable
}

func (r *Route) stepsFrom(p image.Point) int {
	if !onMap(p) {
		return unreachable
	}
	return r.steps[tileIndex(p)]
}

// stepsOut is like stepsFrom, but also counts the way out of a tile that is itself blocked.
func (r *Route) stepsOut(p image.Point) int {
	if !r.Blocked(p) {
		return r.stepsFrom(p)
	}
	best := unreachable
	for _, step := range dirSteps {
		if steps := r.stepsFrom(p.Add(step)); steps != unreachable && (best == unreachable || steps+1 < best) {
			best = steps + 1
		}
	}
	return best
}

// recalculate spreads out from all the end points at once, one step at a time, so
// each tile is first reached from its nearest end.
func (r *Route) recalculate() {
	for i := range r.steps {
		r.steps[i] = unreachable
	}

	var queue []image.Point
	visit := func(p image.Point, steps int) {
		if r.Blocked(p) || r.steps[tileIndex(p)] != unreachable {
			return
		}
		r.steps[tileIndex(p)] = steps
		queue = append(queue, p)
	}

	for _, end := range r.ends {
		visit(end, 0)
	}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, step := range dirSteps {
			visit(p.Add(step), r.steps[tileIndex(p)]+1)
		}
	}
}

// onMap reports whether p is a tile of the largest map. Board.contains is for the current one.
func onMap(p image.Point) bool {
	return p.In(image.Rect(0, 0, mapWidth, mapHeight))
}

// tileIndex returns the position of tile p in the lists that have every tile of the largest map.
func tileIndex(p image.Point) int {
	return p.Y*mapWidth + p.X
}

// tileAt is the reverse of tileIndex.
func tileAt(i int) image.Point {
	return image.Pt(i%mapWidth, i/mapWidth)
}
