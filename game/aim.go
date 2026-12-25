package game

import (
	"image"
	"math"
)

// aimedAt returns the enemy that an attack goes to: the closest one to the mouse cursor, of those
// standing next to a. It returns false if there are none.
func aimedAt(cursor image.Point, a *Adventurer, enemies []*Enemy) (ranked, bool) {
	var best aim
	for _, army := range enemyArmies(enemies) {
		for _, foe := range army {
			if !canAttack(a, foe) {
				continue
			}
			if next := aimAt(foe, cursor); best.foe.occupant == nil || next.closerThan(best) {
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

// body returns where the entity's body is drawn when it stands, without the weapon.
func (e *Entity) body() image.Rectangle {
	x, y := e.drawnFeet()
	scale := e.Size.scale()
	return image.Rect(int(x-bodyLeft*scale), int(y-bodyUp*scale), int(x+bodyRight*scale), int(y))
}

// aim is how close the mouse cursor is to an enemy.
type aim struct {
	foe ranked
	// outside is how far the cursor is from the enemy's body, and 0 on it. middle is how far
	// it is from the middle of the body, for a cursor on several bodies.
	outside, middle float64
}

func aimAt(foe ranked, cursor image.Point) aim {
	body := foe.entity().body()
	// Measure from the middle of the pixel.
	x, y := float64(cursor.X)+0.5, float64(cursor.Y)+0.5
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
