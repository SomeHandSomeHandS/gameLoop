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

	// army is the one that the unit was recruited into, or nil.
	army *Army

	// from is the tile last stood on, and to is the one being walked to. They are
	// the same when the unit is standing on a tile.
	from, to image.Point
	heading  Dir

	// waiting is whether the unit was recruited as a new one and can't move yet, which it
	// can after the next standby phase.
	waiting bool

	// resting is whether the unit, while in no army, had nowhere left to go when it last
	// could move.
	resting bool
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
	if u.army == nil {
		return u.Speed
	}
	return min(u.army.speed(), u.army.leader.Speed)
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
	if u.moving {
		u.resting = false
	} else if u.tilesLeft >= 1 {
		u.resting = true
	}
}

// staysPut reports whether the unit has nowhere to go for now, and so is in the way of others.
func (u *Unit) staysPut() bool {
	if u.army != nil {
		return u.army.settled
	}
	return u.resting
}

// walk is Update at a given speed.
func (u *Unit) walk(route *Route, speed float64) {
	u.turnBack(route)
	if u.arrived() {
		u.from = u.to
		dir, ok := u.nextStep(route)
		if !ok || u.tilesLeft < 1 {
			u.moving = false
			return
		}
		u.setOff(dir)
	}
	u.stepOn(speed)
}

// turnBack has the unit go back to the tile it came from if the one ahead was blocked mid-step.
func (u *Unit) turnBack(route *Route) {
	if route.Blocked(u.to) && !route.Blocked(u.from) {
		u.from, u.to = u.to, u.from
	}
}

// arrived reports whether the unit stands on a tile, instead of being between two.
func (u *Unit) arrived() bool {
	x, y := unitPosition(u.to)
	return u.x == x && u.y == y
}

// setOff has a unit that stands on a tile start on its way to the next one in dir.
func (u *Unit) setOff(dir Dir) {
	u.tilesLeft--
	u.heading = dir
	u.to = u.to.Add(dirSteps[dir])
	u.moving = true
}

// stepOn moves the unit one tick closer to the tile ahead.
func (u *Unit) stepOn(speed float64) {
	x, y := unitPosition(u.to)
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
// goes around tiles that are full or that an army holds, if those there stay, which can mean
// heading for another end point. If they leave no way at all, it goes as far along
// the route as it can. It returns false if the unit has to stay where it is.
func (u *Unit) nextStep(route *Route) (Dir, bool) {
	closed := u.closedTiles(true)
	// It is already here, so it doesn't matter if nobody else can come.
	closed[tileIndex(u.to)] = false
	around := route.avoiding(closed)
	dir, ok := around.Next(u.to, u.heading)
	if !ok && around.stepsFrom(u.to) != 0 {
		dir, ok = route.Next(u.to, u.heading)
	}
	return dir, ok && u.canEnter(u.to.Add(dirSteps[dir]))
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
