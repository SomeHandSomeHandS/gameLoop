package game

import (
	"image"
	"math"
	"testing"
)

func updateTimes(t *testing.T, w *Unit, r *Route, ticks int) {
	t.Helper()
	for range ticks {
		x, y := w.x, w.y
		w.Update(r)
		if d := math.Abs(w.x-x) + math.Abs(w.y-y); d > testSpeed {
			t.Fatalf("unit jumped %v pixels in one tick", d)
		}
	}
}

func checkStandingOn(t *testing.T, w *Unit, tile image.Point) {
	t.Helper()
	x, y := unitPosition(tile)
	if w.x != x || w.y != y || w.moving {
		t.Fatalf("at %v,%v moving=%v; want standing at %v,%v", w.x, w.y, w.moving, x, y)
	}
}

const ticksPerTile = tileSize / testSpeed

func TestUnit_ReachesEndAndStops(t *testing.T) {
	end := image.Pt(3, 2)
	r := NewRoute(testLevel([]image.Point{end}))
	w := NewUnit(testEntity, image.Pt(0, 0))

	updateTimes(t, w, r, ticksPerTile)
	if !w.moving {
		t.Fatal("unit is not moving")
	}
	updateTimes(t, w, r, 10*ticksPerTile)
	checkStandingOn(t, w, end)

	// It sets off again when the end point moves.
	r.SetEnds([]image.Point{{X: 0, Y: 2}})
	updateTimes(t, w, r, 10*ticksPerTile)
	checkStandingOn(t, w, image.Pt(0, 2))
	if w.facing != DirLeft {
		t.Fatal("unit should face left after walking left")
	}
}

func TestUnit_TurnsBackWhenTileAheadIsBlocked(t *testing.T) {
	end := image.Pt(4, 0)
	r := NewRoute(testLevel([]image.Point{end}))
	w := NewUnit(testEntity, image.Pt(0, 0))

	updateTimes(t, w, r, ticksPerTile/2)
	r.SetBlocked(image.Pt(1, 0), true)
	updateTimes(t, w, r, ticksPerTile/2)
	if x, _ := unitPosition(image.Pt(0, 0)); w.x != x {
		t.Fatalf("unit is at x=%v, want back at %v", w.x, x)
	}
	updateTimes(t, w, r, 10*ticksPerTile)
	checkStandingOn(t, w, end)
}

func TestUnit_LeavesTileBlockedUnderIt(t *testing.T) {
	end := image.Pt(4, 0)
	r := NewRoute(testLevel([]image.Point{end}))
	w := NewUnit(testEntity, image.Pt(0, 0))

	r.SetBlocked(image.Pt(0, 0), true)
	updateTimes(t, w, r, 10*ticksPerTile)
	checkStandingOn(t, w, end)
}

func TestUnit_WaitsForWayThrough(t *testing.T) {
	start, end := image.Pt(0, 0), image.Pt(4, 0)
	r := NewRoute(testLevel([]image.Point{end}, column(2, 0, mapHeight-1)...))
	w := NewUnit(testEntity, start)

	updateTimes(t, w, r, 5*ticksPerTile)
	checkStandingOn(t, w, start)

	r.SetBlocked(image.Pt(2, 0), false)
	updateTimes(t, w, r, 5*ticksPerTile)
	checkStandingOn(t, w, end)
}

func TestUnit_RunsAgainAfterHaltingBetweenTiles(t *testing.T) {
	end := image.Pt(1, 0)
	r := NewRoute(testLevel([]image.Point{end}))
	u := NewUnit(testEntity, image.Pt(0, 0))

	updateTimes(t, u, r, ticksPerTile/2)
	u.Halt()
	if u.moving {
		t.Fatal("unit is still running after halting")
	}
	updateTimes(t, u, r, 1)
	if !u.moving {
		t.Fatal("unit slides without running")
	}
	updateTimes(t, u, r, ticksPerTile)
	checkStandingOn(t, u, end)
}
