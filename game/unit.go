package game

import "image"

// These place a sprite's frame so that its feet stand in the middle of a tile.
const (
	unitOffsetX = tileSize/2 - bodyWidth/2
	unitOffsetY = tileSize*3/4 - spriteSize
)

// Unit is an entity that walks by itself. Until an adventurer recruits it, it
// belongs to nobody and heads for the level's end points.
type Unit struct {
	Entity

	// leader is the adventurer whose army the unit is in, or nil.
	leader *Adventurer

	// from is the tile last stood on, and to is the one being walked to. They are
	// the same when the unit is standing on a tile.
	from, to image.Point
	heading  Dir

	// waiting is whether the unit was recruited as a new one and can't move yet, which it
	// can after the next standby phase.
	waiting bool
}

// NewUnit places an army unit on a tile.
func NewUnit(entity Entity, tile image.Point) *Unit {
	x, y := unitPosition(tile)
	return &Unit{Entity: entity.placedAt(x, y), from: tile, to: tile, heading: DirRight}
}

// NewUnits places one unit on each start point, all of the same kind.
func NewUnits(entity Entity, starts []image.Point) []*Unit {
	units := make([]*Unit, len(starts))
	for i, start := range starts {
		units[i] = NewUnit(entity, start)
	}
	return units
}

// pace returns the slowest speed that the unit might walk at.
func (u *Unit) pace() float64 {
	if u.leader == nil {
		return u.Speed
	}
	return min(u.leader.army.speed(), u.leader.Speed)
}

// Halt keeps the unit where it is, even between two tiles.
func (u *Unit) Halt() {
	u.moving = false
}

// Update moves the unit one tick along the route. It looks up the way again at
// every tile, so it follows any change to the route. It waits where it is at an
// end point, when there is no way through or when the next tile is full, and sets
// off again if that changes.
func (u *Unit) Update(route *Route) {
	u.walk(route, u.Speed)
}

// walk is Update at a given speed.
func (u *Unit) walk(route *Route, speed float64) {
	if route.Blocked(u.to) && !route.Blocked(u.from) {
		// The tile ahead was blocked mid-step, so turn back.
		u.from, u.to = u.to, u.from
	}

	x, y := unitPosition(u.to)
	if u.x == x && u.y == y {
		u.from = u.to
		if u.tilesLeft < 1 {
			u.moving = false
			return
		}
		dir, ok := u.nextStep(route)
		if !ok {
			u.moving = false
			return
		}
		u.tilesLeft--
		u.heading = dir
		u.to = u.to.Add(dirSteps[dir])
		x, y = unitPosition(u.to)
	}

	if x > u.x {
		u.facing = DirRight
	} else if x < u.x {
		u.facing = DirLeft
	}
	// Set this here too, for a unit that was halted between two tiles.
	u.moving = true
	u.x = approach(u.x, x, speed)
	u.y = approach(u.y, y, speed)
}

// nextStep returns the direction to walk from the tile that the unit stands on. It
// goes around tiles filled by entities that are standing still, which can mean
// heading for another end point. If they leave no way at all, it goes as far along
// the route as it can. It returns false if the unit has to stay where it is.
func (u *Unit) nextStep(route *Route) (Dir, bool) {
	full := u.fullTiles(true)
	// It is already here, so it doesn't matter if nobody else fits.
	full[tileIndex(u.to)] = false
	around := route.avoiding(full)
	dir, ok := around.Next(u.to, u.heading)
	if !ok && around.stepsFrom(u.to) != 0 {
		dir, ok = route.Next(u.to, u.heading)
	}
	return dir, ok && u.fits(u.to.Add(dirSteps[dir]))
}

// occupied returns both the tile that the unit is leaving and the one it is
// walking to, so that there is room for it whether it carries on or turns back.
func (u *Unit) occupied() [2]image.Point {
	return [2]image.Point{u.from, u.to}
}

func (u *Unit) standsOn() image.Point {
	return u.to
}

// unitPosition returns where to draw a sprite's frame for it to stand on tile.
func unitPosition(tile image.Point) (x, y float64) {
	return float64(tile.X*tileSize + unitOffsetX), float64(tile.Y*tileSize + unitOffsetY)
}

// approach moves from towards to by up to speed.
func approach(from, to, speed float64) float64 {
	return min(max(to, from-speed), from+speed)
}

// reachable returns a route over ground on which every tile that the unit can walk to has a
// way. The tiles next to it are included in case its own was just blocked.
func (u *Unit) reachable(ground *Route) *Route {
	from := []image.Point{u.to}
	for _, step := range dirSteps {
		from = append(from, u.to.Add(step))
	}
	return ground.To(from...)
}
