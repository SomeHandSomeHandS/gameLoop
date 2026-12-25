package game

import (
	"image"
	"math"
)

// Adventurer is an entity that a player controls. It leads exactly one army.
type Adventurer struct {
	Entity

	// heading is the direction last walked in. Unlike facing it can be up or down,
	// so the army knows where behind and in front are.
	heading Dir

	army Army
}

// NewAdventurer places an adventurer at x, y, standing idle, with an empty army.
func NewAdventurer(entity Entity, x, y float64) *Adventurer {
	return &Adventurer{Entity: entity.placedAt(x, y), heading: DirRight}
}

// Recruit adds the units within reach to the adventurer's army. Units that are
// already in an army stay in it.
func (a *Adventurer) Recruit(units []*Unit) {
	for _, u := range units {
		if u.leader == nil && a.reaches(u) {
			a.enlist(u)
		}
	}
}

// enlist puts a unit that has no leader last in the adventurer's army.
func (a *Adventurer) enlist(u *Unit) {
	u.leader = a
	a.army.units = append(a.army.units, u)
}

// Command tells the adventurer's own army what to do. Units recruited later do
// the same.
func (a *Adventurer) Command(c Command) {
	a.army.command = c
}

// LeadArmy moves the adventurer's army one tick, following its command. route is
// the way to the level's end points, and ground is where units can follow.
func (a *Adventurer) LeadArmy(route, ground *Route) {
	a.army.update(a, route, ground)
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
