package game

import (
	"image"
	"image/color"
	"maps"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
)

// outlookTicks is how often the outlook is worked out again, apart from the start of every phase.
// That takes too long to do in every tick, and nobody notices the difference.
const outlookTicks = 10

// outlook is what the adventurer and the units are about to do, if the player gives no more orders and
// the adventurer stays where it is.
type outlook struct {
	// marches are the units that are on their way somewhere, or will be in the next main phase.
	marches map[*Entity]bool
	// fights are those who take part in the battle of the next combat phase, or of this one.
	fights map[*Entity]bool
}

// updateOutlook works out the outlook if it is time for that.
func (g *Game) updateOutlook() {
	if g.outlookAge++; g.outlookAge >= outlookTicks || g.phases.starting() {
		g.outlook, g.outlookAge = g.lookAhead(), 0
	}
}

// lookAhead returns the outlook from now on. It plays the movement ahead on a copy of the game, so it
// follows all the same rules as the real one, such as how far everyone's speed takes them.
func (g *Game) lookAhead() outlook {
	o := outlook{marches: map[*Entity]bool{}, fights: map[*Entity]bool{}}
	ahead, originals := g.copyToMove()
	from := map[*Unit]image.Point{}
	for _, u := range ahead.units {
		from[u] = u.to
		if !u.arrived() {
			o.marches[originals[&u.Entity]] = true
		}
	}

	if g.phases.current == PhaseMain {
		ahead.playMovement()
		maps.Copy(o.fights, ahead.fighters(originals))
	}
	ahead.phases = PhaseLoop{current: PhaseMain}
	for _, u := range ahead.units {
		// The next standby phase comes first.
		u.waiting = false
	}
	ahead.playMovement()
	switch g.phases.current {
	case PhaseMain:
	case PhaseCombat:
		if g.battle != nil {
			o.fights = standingIn(slices.Concat(g.battle.round, g.battle.waiting))
		}
	default:
		o.fights = ahead.fighters(originals)
	}

	for _, u := range ahead.units {
		if u.to != from[u] {
			o.marches[originals[&u.Entity]] = true
		}
	}
	return o
}

// playMovement plays what is left of the main phase, or less if nobody can move anymore.
func (g *Game) playMovement() {
	ticks := g.phases.ticksLeft()
	if g.phases.paused {
		// There is no hurry then.
		ticks = phases[PhaseMain].ticks
	}
	// An army that is stuck can need a few ticks to find another way.
	const patience = 3
	for still := 0; ticks > 0 && still < patience; ticks-- {
		g.move()
		g.phases.tick = min(g.phases.tick+1, phases[PhaseMain].ticks-1)
		still++
		if slices.ContainsFunc(g.units, func(u *Unit) bool { return u.moving }) {
			still = 0
		}
	}
}

// fighters returns who would take part in a battle if the main phase ended now. originals has the
// entities that those in this game are copies of.
func (g *Game) fighters(originals map[*Entity]*Entity) map[*Entity]bool {
	fighters := map[*Entity]bool{}
	b := newBattle(g.phases.number(), g.roll, g.player, g.units, standing(g.enemies))
	for e := range standingIn(b.waiting) {
		fighters[originals[e]] = true
	}
	return fighters
}

// standingIn returns the friendly entities that take part in these fights, without those that are over.
func standingIn(fights []*fight) map[*Entity]bool {
	in := map[*Entity]bool{}
	for _, f := range fights {
		if !f.valid() {
			continue
		}
		for _, m := range f.members {
			if m.standing() {
				in[m.entity()] = true
			}
		}
	}
	return in
}

// copyToMove returns a copy of the game in which units can move without changing anything in this one,
// and which entity each of the copied ones is from. The adventurer stands still in it. It shares
// the enemies, which don't move.
func (g *Game) copyToMove() (*Game, map[*Entity]*Entity) {
	player := *g.player
	player.moving = false
	originals := map[*Entity]*Entity{&player.Entity: &g.player.Entity}
	crowd := &Crowd{board: g.crowd.board}
	player.crowd = crowd

	units := map[*Unit]*Unit{}
	copied := make([]*Unit, len(g.units))
	for i, u := range g.units {
		v := *u
		v.crowd = crowd
		units[u], copied[i] = &v, &v
		originals[&v.Entity] = &u.Entity
	}
	copiesOf := func(us []*Unit) []*Unit {
		copies := make([]*Unit, len(us))
		for i, u := range us {
			copies[i] = units[u]
		}
		return copies
	}
	player.armies, player.active = nil, nil
	for _, army := range g.player.armies {
		a := *army
		a.leader, a.units, a.behind = &player, copiesOf(army.units), units[army.behind]
		for _, u := range a.units {
			u.army = &a
		}
		if p := army.plan; p != nil {
			a.plan = &plan{goal: p.goal, units: copiesOf(p.units), places: map[*Unit]image.Point{}, left: p.left}
			for u, place := range p.places {
				a.plan.places[units[u]] = place
			}
		}
		player.armies = append(player.armies, &a)
	}
	for _, m := range g.crowd.members {
		switch m := m.(type) {
		case *Adventurer:
			crowd.members = append(crowd.members, &player)
		case *Unit:
			crowd.members = append(crowd.members, units[m])
		default:
			crowd.members = append(crowd.members, m)
		}
	}
	return &Game{
		player: &player, units: copied, enemies: g.enemies, crowd: crowd,
		route: g.route, phases: g.phases, roll: g.roll,
	}, originals
}

// These are the icons for the outlook, drawn like the signs in pursuit.go.
var (
	bootsArt = []string{
		"oooo oooo   ",
		"o##o o##o   ",
		"o..o o..o   ",
		"o..o o..o   ",
		"o..ooo..ooo ",
		"o....oo...oo",
		"o.....o....o",
		"oooooooooooo",
	}
	swordArt = []string{
		"     oooo",
		"    o...o",
		"oo o...o ",
		"o#o...o  ",
		"o##..o   ",
		" o##o    ",
		"o#o##o   ",
		"oo  oo   ",
	}

	bootsImage = newSignImage(bootsArt, color.RGBA{R: 255, G: 190, B: 70, A: 255}, color.RGBA{R: 255, G: 250, B: 225, A: 255})
	swordImage = newSignImage(swordArt, color.RGBA{R: 235, G: 240, B: 250, A: 255}, color.RGBA{R: 250, G: 195, B: 50, A: 255})
)

// iconHeight is how high the icons are.
const iconHeight = 8

// icons returns the icons for a group of entities: boots if any of them marches, and a sword if any
// will battle.
func (o outlook) icons(group []*Entity) []*ebiten.Image {
	var icons []*ebiten.Image
	if slices.ContainsFunc(group, func(e *Entity) bool { return o.marches[e] }) {
		icons = append(icons, bootsImage)
	}
	if slices.ContainsFunc(group, func(e *Entity) bool { return o.fights[e] }) {
		icons = append(icons, swordImage)
	}
	return icons
}

// iconsWidth returns how wide icons are next to each other.
func iconsWidth(icons []*ebiten.Image) int {
	width := 0
	for i, img := range icons {
		if i > 0 {
			width++
		}
		width += img.Bounds().Dx()
	}
	return width
}

// drawIcons draws icons next to each other, from corner to the right.
func drawIcons(screen *ebiten.Image, icons []*ebiten.Image, corner image.Point) {
	for _, img := range icons {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(corner.X), float64(corner.Y))
		screen.DrawImage(img, op)
		corner.X += img.Bounds().Dx() + 1
	}
}

// iconGroups returns the friendly entities who are standing, in the groups that share their icons: the
// adventurer, and the units on one tile that are in the same army, or in none.
func (g *Game) iconGroups() [][]*Entity {
	type place struct {
		army *Army
		tile image.Point
	}
	var groups [][]*Entity
	if g.player.healthLeft() > 0 {
		groups = append(groups, []*Entity{&g.player.Entity})
	}
	index := map[place]int{}
	for _, u := range g.units {
		if u.healthLeft() <= 0 {
			continue
		}
		p := place{u.army, u.standsOn()}
		i, ok := index[p]
		if !ok {
			i = len(groups)
			index[p] = i
			groups = append(groups, nil)
		}
		groups[i] = append(groups[i], &u.Entity)
	}
	return groups
}

// drawOutlook draws the icons of each group below it, or next to it at the bottom of the map.
func (g *Game) drawOutlook(screen *ebiten.Image) {
	edge := g.levels.current.board.pixels()
	var taken []image.Rectangle
	for _, group := range g.iconGroups() {
		icons := g.outlook.icons(group)
		if len(icons) == 0 {
			continue
		}
		middle, lowest := 0.0, 0.0
		for _, e := range group {
			x, y := e.drawnFeet()
			middle += x / float64(len(group))
			lowest = max(lowest, y)
		}
		size := image.Pt(iconsWidth(icons), iconHeight)
		// Below the line that shows whose side they are on, but still on the map.
		corner := image.Pt(int(middle)-size.X/2, int(lowest)+4)
		if corner.Y+size.Y > edge.Y {
			// There is no room below them, so they go to the right instead, past the positions.
			corner = image.Pt(int(middle)+tileSize+2, edge.Y-size.Y)
			if corner.X+size.X > edge.X {
				corner.X = int(middle) - tileSize - 2 - size.X
			}
		}
		corner.X = min(max(corner.X, 0), edge.X-size.X)
		spot := image.Rectangle{Min: corner, Max: corner.Add(size)}
		// Next to those of another group on the same tile, on the side with room for them.
		for _, other := range taken {
			if !spot.Overlaps(other) {
				continue
			}
			left := other.Max.X + 1
			if left+size.X > edge.X {
				left = other.Min.X - 1 - size.X
			}
			spot = spot.Add(image.Pt(left-spot.Min.X, 0))
		}
		taken = append(taken, spot)
		drawIcons(screen, icons, spot.Min)
	}
}

// drawPanelOutlook draws the icons in the panel: those of the active army at the end of its first line,
// and those of everyone friendly on the selected tile at the end of the first line about them.
func (g *Game) drawPanelOutlook(screen *ebiten.Image) {
	draw := func(group []*Entity, top int) {
		icons := g.outlook.icons(group)
		// The letters of a line start 3 pixels below its top.
		drawIcons(screen, icons, image.Pt(panelLeft+panelChars*charWidth-iconsWidth(icons), top+3))
	}
	if army := g.player.active; army != nil {
		draw(standingAt(army.units, nil), armyTop)
	}
	if g.selected != nil {
		group := standingAt(g.units, g.selected)
		if g.player.healthLeft() > 0 && g.player.standsOn() == *g.selected {
			group = append(group, &g.player.Entity)
		}
		draw(group, tileTop+panelLine)
	}
}

// standingAt returns the units on tile, or all of them without one, that haven't fallen.
func standingAt(units []*Unit, tile *image.Point) []*Entity {
	var group []*Entity
	for _, u := range units {
		if u.healthLeft() > 0 && (tile == nil || u.standsOn() == *tile) {
			group = append(group, &u.Entity)
		}
	}
	return group
}
