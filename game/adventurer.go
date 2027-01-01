package game

import (
	"image"
	"math"
	"slices"
)

// Adventurer is an entity that a player controls. It can have several armies,
// of which only one is attached to it.
type Adventurer struct {
	Entity

	// heading is the direction last walked in. Unlike facing it can be up or down,
	// so the army knows where behind and in front are.
	heading Dir

	armies []*Army
	// active is the army that the player's commands go to. It is nil only without armies.
	active *Army
	// formation is the command to follow that an army gets when it is attached.
	formation Command
}

// NewAdventurer places an adventurer at x, y, standing idle, without an army.
func NewAdventurer(entity Entity, x, y float64) *Adventurer {
	return &Adventurer{Entity: entity.placedAt(x, y), heading: DirRight}
}

// Recruit adds the units within reach to the adventurer's attached army. Units that are
// already in an army stay in it.
func (a *Adventurer) Recruit(units []*Unit) {
	for _, u := range units {
		if u.army == nil && a.reaches(u) {
			a.enlist(u, a.formation, CommandMarch)
		}
	}
}

// enlist puts a unit that isn't in an army last in one with command c. With a command to follow that
// is the attached army, or a new one if there is none. If the attached one has no room for it, the
// unit gets the command overflow instead. For other commands see armyHere.
func (a *Adventurer) enlist(u *Unit, c, overflow Command) {
	var army *Army
	if c.follows() {
		if army = a.attached(); army != nil && !army.hasRoomFor(u) {
			army, c = nil, overflow
		}
	}
	if army == nil && !c.follows() {
		army = a.armyHere(u, c)
	}
	if army == nil {
		army = a.newArmy(c)
	}
	u.army = army
	army.units = append(army.units, u)
}

// newArmy adds an army without units.
func (a *Adventurer) newArmy(c Command) *Army {
	army := &Army{leader: a, number: a.freeNumber(), command: c}
	a.armies = append(a.armies, army)
	if a.active == nil {
		a.active = army
	}
	return army
}

// armyHere returns an army with command c that all stands on the unit's tile and has room for it, or
// nil. Unless the army is stopped, it also has to be able to move as soon as the unit, so that nobody has to
// wait.
func (a *Adventurer) armyHere(u *Unit, c Command) *Army {
	for _, army := range a.armies {
		elsewhere := func(v *Unit) bool {
			return v.to != u.to || !v.arrived() || c != CommandStop && v.waiting != u.waiting
		}
		if army.command == c && army.hasRoomFor(u) && !slices.ContainsFunc(army.units, elsewhere) {
			return army
		}
	}
	return nil
}

// freeNumber returns the lowest number that no army has.
func (a *Adventurer) freeNumber() int {
	n := 1
	for slices.ContainsFunc(a.armies, func(army *Army) bool { return army.number == n }) {
		n++
	}
	return n
}

// attached returns the army that follows the adventurer, or nil. There is never more than one.
func (a *Adventurer) attached() *Army {
	for _, army := range a.armies {
		if army.attached() {
			return army
		}
	}
	return nil
}

// Command tells the active army what to do. A command to follow attaches it, and any army that
// was attached before stops. The other commands detach it. How to follow is also remembered for
// the next army that is attached.
func (a *Adventurer) Command(c Command) {
	if c.follows() {
		a.formation = c
	}
	if a.active == nil {
		return
	}
	if old := a.attached(); c.follows() && old != nil && old != a.active {
		old.command = CommandStop
	}
	a.active.command = c
	a.active.settled = false
}

// Move sends the active army to a tile, which detaches it.
func (a *Adventurer) Move(goal image.Point) {
	a.Command(CommandMove)
	if a.active != nil {
		a.active.goal = goal
	}
}

// ToggleAttached detaches the active army if it is attached, so that it stops, and attaches it
// if it isn't.
func (a *Adventurer) ToggleAttached() {
	if a.active != nil && a.active.attached() {
		a.Command(CommandStop)
	} else {
		a.Command(a.formation)
	}
}

// Rotate has the units of the active army change places, one to the right or, with -1, to the
// left. In the combat phase they do so once it is over, as fights go by the positions at their start.
func (a *Adventurer) Rotate(turns int) {
	if a.active != nil {
		a.active.turns += turns
	}
}

// rotateArmies carries out the orders to rotate.
func (a *Adventurer) rotateArmies() {
	for _, army := range a.armies {
		if army.turns != 0 {
			army.rotate()
		}
	}
}

// removeUnits takes units out of the adventurer's armies, and disbands those left empty.
func (a *Adventurer) removeUnits(remove func(*Unit) bool) {
	for _, army := range a.armies {
		army.units = slices.DeleteFunc(army.units, remove)
	}
	a.disbandEmpty()
}

// disbandEmpty disbands armies without units. If the active one is gone, another takes its place.
func (a *Adventurer) disbandEmpty() {
	a.armies = slices.DeleteFunc(a.armies, func(army *Army) bool { return len(army.units) == 0 })
	if !slices.Contains(a.armies, a.active) {
		a.active = a.attached()
		if a.active == nil && len(a.armies) > 0 {
			a.active = a.armies[0]
		}
	}
}

// leaveArmies has the adventurer start over without any army.
func (a *Adventurer) leaveArmies() {
	a.armies, a.active, a.formation = nil, nil, CommandFollowBehind
}

// LeadArmies moves the adventurer's armies one tick, following their commands. route is
// the way to the level's end points.
func (a *Adventurer) LeadArmies(route *Route) {
	for _, army := range a.armies {
		army.update(route)
	}
}

// occupied returns the tile that the adventurer stands on.
func (a *Adventurer) occupied() [2]image.Point {
	return [2]image.Point{a.tile(), a.tile()}
}

func (a *Adventurer) standsOn() image.Point {
	return a.tile()
}

// reaches reports whether u is close enough to recruit.
func (a *Adventurer) reaches(u *Unit) bool {
	ax, ay := a.feet()
	ux, uy := u.feet()
	return math.Hypot(ux-ax, uy-ay) <= recruitRange
}
