package game

import (
	"image"
	"math"
	"testing"
)

func updateTimes(t *testing.T, w *Walker, r *Route, ticks int) {
	t.Helper()
	for range ticks {
		x, y := w.sprite.x, w.sprite.y
		w.Update(r)
		if d := math.Abs(w.sprite.x-x) + math.Abs(w.sprite.y-y); d > testSpeed {
			t.Fatalf("walker jumped %v pixels in one tick", d)
		}
	}
}

func checkStandingOn(t *testing.T, w *Walker, tile image.Point) {
	t.Helper()
	x, y := walkerPosition(tile)
	if w.sprite.x != x || w.sprite.y != y || w.sprite.moving {
		t.Fatalf("at %v,%v moving=%v; want standing at %v,%v", w.sprite.x, w.sprite.y, w.sprite.moving, x, y)
	}
}

const ticksPerTile = tileSize / testSpeed

func TestWalker_ReachesEndAndStops(t *testing.T) {
	end := image.Pt(3, 2)
	r := NewRoute(testLevel([]image.Point{end}))
	w := NewWalker(testAdventurer, image.Pt(0, 0))

	updateTimes(t, w, r, ticksPerTile)
	if !w.sprite.moving {
		t.Fatal("walker is not moving")
	}
	updateTimes(t, w, r, 10*ticksPerTile)
	checkStandingOn(t, w, end)

	// It sets off again when the end point moves.
	r.SetEnds([]image.Point{{X: 0, Y: 2}})
	updateTimes(t, w, r, 10*ticksPerTile)
	checkStandingOn(t, w, image.Pt(0, 2))
	if w.sprite.facing != DirLeft {
		t.Fatal("walker should face left after walking left")
	}
}

func TestWalker_TurnsBackWhenTileAheadIsBlocked(t *testing.T) {
	end := image.Pt(4, 0)
	r := NewRoute(testLevel([]image.Point{end}))
	w := NewWalker(testAdventurer, image.Pt(0, 0))

	updateTimes(t, w, r, ticksPerTile/2)
	r.SetBlocked(image.Pt(1, 0), true)
	updateTimes(t, w, r, ticksPerTile/2)
	if x, _ := walkerPosition(image.Pt(0, 0)); w.sprite.x != x {
		t.Fatalf("walker is at x=%v, want back at %v", w.sprite.x, x)
	}
	updateTimes(t, w, r, 10*ticksPerTile)
	checkStandingOn(t, w, end)
}

func TestWalker_LeavesTileBlockedUnderIt(t *testing.T) {
	end := image.Pt(4, 0)
	r := NewRoute(testLevel([]image.Point{end}))
	w := NewWalker(testAdventurer, image.Pt(0, 0))

	r.SetBlocked(image.Pt(0, 0), true)
	updateTimes(t, w, r, 10*ticksPerTile)
	checkStandingOn(t, w, end)
}

func TestWalker_WaitsForWayThrough(t *testing.T) {
	start, end := image.Pt(0, 0), image.Pt(4, 0)
	r := NewRoute(testLevel([]image.Point{end}, column(2, 0, mapHeight-1)...))
	w := NewWalker(testAdventurer, start)

	updateTimes(t, w, r, 5*ticksPerTile)
	checkStandingOn(t, w, start)

	r.SetBlocked(image.Pt(2, 0), false)
	updateTimes(t, w, r, 5*ticksPerTile)
	checkStandingOn(t, w, end)
}
