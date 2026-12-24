package game

import (
	"image"
	"math"
)

// aimedAt returns the enemy that a click attacks: the closest one to it, of those standing next
// to a. It returns false for a click that isn't on or next to any of them.
func aimedAt(click image.Point, a *Adventurer, enemies []*Enemy) (ranked, bool) {
	var best aim
	for _, army := range enemyArmies(enemies) {
		for _, foe := range army {
			if !canAttack(a, foe) || !reachedBy(foe, click) {
				continue
			}
			if next := aimAt(foe, click); best.foe.occupant == nil || next.closerThan(best) {
				best = next
			}
		}
	}
	return best.foe, best.foe.occupant != nil
}

// canAttack reports whether a and foe stand next to each other, both with health left.
func canAttack(a *Adventurer, foe ranked) bool {
	return a.healthLeft() > 0 && foe.standing() && facing(ranked{occupant: a}, foe)
}

// reachedBy reports whether a click counts for an enemy: on the enemy itself, on its tile, or
// on a tile next to it.
func reachedBy(foe ranked, click image.Point) bool {
	e := foe.occupant.(*Enemy)
	tile := image.Pt(click.X/tileSize, click.Y/tileSize)
	return e.holds(tile) || e.touches(tile) || click.In(e.body())
}

// body returns where the entity's body is drawn when it stands, without the weapon.
func (e *Entity) body() image.Rectangle {
	x, y := e.drawnFeet()
	scale := e.Size.scale()
	return image.Rect(int(x-bodyLeft*scale), int(y-bodyUp*scale), int(x+bodyRight*scale), int(y))
}

// aim is how close a click is to an enemy.
type aim struct {
	foe ranked
	// outside is how far the click is from the enemy's body, and 0 on it. middle is how far
	// it is from the middle of the body, for a click on several bodies.
	outside, middle float64
}

func aimAt(foe ranked, click image.Point) aim {
	body := foe.entity().body()
	// Measure from the middle of the clicked pixel.
	x, y := float64(click.X)+0.5, float64(click.Y)+0.5
	left, right := float64(body.Min.X), float64(body.Max.X)
	top, bottom := float64(body.Min.Y), float64(body.Max.Y)
	return aim{
		foe:     foe,
		outside: math.Hypot(max(left-x, 0, x-right), max(top-y, 0, y-bottom)),
		middle:  math.Hypot(x-(left+right)/2, y-(top+bottom)/2),
	}
}

// closerThan reports whether to attack a's enemy instead of b's. If both are equally
// close, it is the one with the lower position.
func (a aim) closerThan(b aim) bool {
	if a.outside != b.outside {
		return a.outside < b.outside
	}
	if a.middle != b.middle {
		return a.middle < b.middle
	}
	return a.foe.position < b.foe.position
}
