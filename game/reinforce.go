package game

import (
	"image"
	"slices"
)

// inOtherArmy reports whether m is a unit that isn't in the same army as u. Units that nobody has
// recruited count as one army here.
func (u *Unit) inOtherArmy(m occupant) bool {
	v, ok := m.(*Unit)
	return ok && v.army != u.army
}

// closedTiles reports for each tile whether the unit can't walk onto it: it has no room, or units
// of another army are there. With standingOnly it leaves out those who are about to go on.
func (u *Unit) closedTiles(standingOnly bool) [tilesPerLayer]bool {
	closed := u.fullTiles(standingOnly)
	if u.crowd == nil {
		return closed
	}
	for i, used := range u.crowd.usedBy(func(m occupant) bool {
		return u.inOtherArmy(m) && !(standingOnly && !m.(*Unit).staysPut())
	}) {
		closed[i] = closed[i] || used > 0
	}
	return closed
}

// canEnter reports whether the unit can walk onto p right now.
func (u *Unit) canEnter(p image.Point) bool {
	return onMap(p) && !u.closedTiles(false)[tileIndex(p)]
}

// heldByOthers reports for each tile whether units of another army stay there. It leaves out
// tiles that the army is on too, as it can be when it has just been recruited there.
func (a *Army) heldByOthers() [tilesPerLayer]bool {
	var held [tilesPerLayer]bool
	if a.leader.crowd == nil {
		return held
	}
	for i, used := range a.leader.crowd.usedBy(func(m occupant) bool {
		u, ok := m.(*Unit)
		return ok && u.army != a && u.staysPut()
	}) {
		held[i] = used > 0
	}
	for _, u := range a.units {
		held[tileIndex(u.to)] = false
	}
	return held
}

// blocker returns a unit of another army that is on p, or nil.
func (u *Unit) blocker(p image.Point) *Unit {
	if u.crowd == nil {
		return nil
	}
	for _, m := range u.crowd.members {
		if tiles := m.occupied(); u.inOtherArmy(m) && (tiles[0] == p || tiles[1] == p) {
			return m.(*Unit)
		}
	}
	return nil
}

// goesOn reports whether the unit will leave its tile by itself. If its army waits for another
// one, that depends on the other. Armies that wait for each other don't go on.
func (u *Unit) goesOn() bool {
	passed := map[*Army]bool{}
	for {
		switch {
		case u.moving:
			return true
		case u.staysPut() || passed[u.army]:
			return false
		case u.army == nil || u.army.behind == nil:
			return true
		}
		passed[u.army] = true
		u = u.army.behind
	}
}

// linked reports whether p and q are the same tile, or next to each other without going diagonally.
func linked(p, q image.Point) bool {
	d := p.Sub(q)
	return d.X*d.X+d.Y*d.Y <= 1
}

// fit reports whether units fit in one army.
func fit(units []*Unit) bool {
	return spaceOf(units) <= armySpace
}

// Reinforce orders the active army to take in units from armies next to it, as many as fit, or
// calls that off. It is carried out in the main phase.
func (a *Adventurer) Reinforce() {
	if a.active != nil {
		a.active.reinforcing = !a.active.reinforcing && a.active.hasSpace()
		a.active.reinforced = false
	}
}

// hasSpace reports whether the smallest unit of another of the adventurer's armies would fit in.
func (a *Army) hasSpace() bool {
	for _, other := range a.leader.armies {
		if other != a && slices.ContainsFunc(other.units, a.hasRoomFor) {
			return true
		}
	}
	return false
}

// reinforceArmies carries out the orders to reinforce for one tick of the main phase. inTime reports whether
// there is time for a step at a speed.
func (a *Adventurer) reinforceArmies(inTime func(speed float64) bool) {
	for _, army := range slices.Clone(a.armies) {
		if !army.reinforcing || len(army.units) == 0 {
			continue
		}
		if !slices.ContainsFunc(army.units, func(u *Unit) bool { return !u.arrived() }) {
			a.reinforce(army, inTime)
		}
		if !army.hasSpace() {
			army.reinforcing = false
		}
	}
	a.disbandEmpty()
}

// reinforce has units from armies next to army join it, if they can still take a step. They go in the order
// of their positions, and walk onto a tile that the army is on. Everyone in it waits for them to
// arrive.
func (a *Adventurer) reinforce(army *Army, inTime func(speed float64) bool) {
	there := slices.Clone(army.units)
	for _, other := range a.armies {
		if other == army {
			continue
		}
		for _, u := range slices.Clone(other.units) {
			if u.waiting || u.healthLeft() <= 0 || !u.arrived() || !army.hasRoomFor(u) {
				continue
			}
			to, ok := army.openTileBy(u, there)
			if !ok {
				continue
			}
			if to != u.to && (u.tilesLeft < 1 || !inTime(min(u.Speed, army.speed()))) {
				continue
			}
			other.units = slices.DeleteFunc(slices.Clone(other.units), func(v *Unit) bool { return v == u })
			army.units = append(slices.Clone(army.units), u)
			u.army = army
			u.from, u.moving = u.to, false
			if to != u.to {
				u.setOff(dirTo(u.to, to))
			}
			army.settled, other.settled = false, false
			army.reinforced = true
		}
	}
}

// openTileBy returns the tile of one of units that is linked to the one u is on and has room for it.
func (a *Army) openTileBy(u *Unit, units []*Unit) (image.Point, bool) {
	for _, v := range units {
		if v.healthLeft() > 0 && linked(u.to, v.to) && (u.to == v.to || u.fits(v.to)) {
			return v.to, true
		}
	}
	return image.Point{}, false
}

// dirTo returns the direction from p to the tile q next to it.
func dirTo(p, q image.Point) Dir {
	for dir, step := range dirSteps {
		if p.Add(step) == q {
			return dir
		}
	}
	return DirUp
}

// finishReinforcing ends the orders to reinforce that were carried out in this main phase. The others
// stay for the next one.
func (a *Adventurer) finishReinforcing() {
	for _, army := range a.armies {
		if army.reinforced {
			army.reinforcing, army.reinforced = false, false
		}
	}
}

// canSwapWith reports whether the units in front of the two armies can change places: they stand
// on the same tile or next to each other, neither is new, and both still fit where they go.
func (a *Army) canSwapWith(b *Army) bool {
	if a == b || len(a.units) == 0 || len(b.units) == 0 {
		return false
	}
	u, v := a.units[0], b.units[0]
	for _, w := range []*Unit{u, v} {
		if w.waiting || w.healthLeft() <= 0 || !w.arrived() {
			return false
		}
	}
	return linked(u.to, v.to) &&
		fit(append([]*Unit{v}, a.units[1:]...)) && fit(append([]*Unit{u}, b.units[1:]...)) &&
		u.fitsInsteadOf(v) && v.fitsInsteadOf(u)
}

// fitsInsteadOf reports whether there is room for u on v's tile once v has gone to u's.
func (u *Unit) fitsInsteadOf(v *Unit) bool {
	if u.crowd == nil || u.to == v.to {
		return true
	}
	i := tileIndex(v.to)
	used := u.crowd.usedBy(func(m occupant) bool { return m != occupant(u) && m != occupant(v) })
	return used[i]+u.Size.space() <= u.crowd.board.tiles[i].Capacity
}

// swapPartners returns the armies that the active one can swap its front unit with.
func (a *Adventurer) swapPartners() []*Army {
	var partners []*Army
	for _, army := range a.armies {
		if a.active != nil && a.active.canSwapWith(army) {
			partners = append(partners, army)
		}
	}
	return partners
}

// pressSwap orders the active army to swap its front unit with the army next to it. If there are
// several, the player has to click one of them next. Pressing it again calls it off.
func (g *Game) pressSwap() {
	army := g.player.active
	if army == nil {
		return
	}
	if g.choosing || army.swapWith != nil {
		g.choosing, army.swapWith = false, nil
		return
	}
	switch partners := g.player.swapPartners(); len(partners) {
	case 0:
	case 1:
		army.swapWith = partners[0]
	default:
		g.choosing = true
	}
}

// chooseSwap handles a click on tile while the player is choosing an army to swap with. Any other
// tile calls it off.
func (g *Game) chooseSwap(tile image.Point) {
	g.choosing = false
	for _, army := range g.player.swapPartners() {
		if army.units[0].to == tile {
			g.player.active.swapWith = army
			return
		}
	}
}

// swapFronts carries out the orders to swap. An order is off if the two are no longer next to each
// other. Each unit takes over the other's position and tile.
func (a *Adventurer) swapFronts() {
	for _, army := range a.armies {
		other := army.swapWith
		army.swapWith = nil
		if other == nil || !slices.Contains(a.armies, other) || !army.canSwapWith(other) {
			continue
		}
		army.units, other.units = slices.Clone(army.units), slices.Clone(other.units)
		u, v := army.units[0], other.units[0]
		army.units[0], other.units[0] = v, u
		u.army, v.army = other, army
		from, to := u.to, v.to
		u.putOn(to)
		v.putOn(from)
		army.settled, other.settled = false, false
	}
}

// putOn puts the unit on tile. It is still drawn where it was, and slides over from there.
func (u *Unit) putOn(tile image.Point) {
	x, y := unitPosition(tile)
	u.shift.x += u.x - x
	u.shift.y += u.y - y
	u.x, u.y = x, y
	u.from, u.to = tile, tile
}
