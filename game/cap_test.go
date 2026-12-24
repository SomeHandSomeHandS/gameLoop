package game

import (
	"image"
	"testing"
)

func TestFriendlyCount(t *testing.T) {
	want := map[Size]int{SizeVerySmall: 1, SizeSmall: 1, SizeMedium: 2, SizeLarge: 2, SizeVeryLarge: 5}
	for size := range sizes {
		if got := size.count(); got != want[size] {
			t.Errorf("%v counts %d, want %d", size, got, want[size])
		}
	}

	a := adventurerOn(farAway) // medium, 2
	units := unitsOn(image.Pt(5, 5), SizeVerySmall, SizeLarge, SizeVeryLarge)
	c := NewCrowd(testLevel(nil).board, a, units)
	c.addEnemies([]*Enemy{NewBoss(sized(SizeVeryLarge), image.Pt(2, 2))})
	if got := c.friendlyCount(); got != 10 {
		t.Errorf("got %d, want 10 without the boss", got)
	}
	// Recruiting only moves units into the army.
	a.Recruit(units)
	if got := c.friendlyCount(); got != 10 {
		t.Errorf("got %d after recruiting, want 10", got)
	}
}

func TestFriendlyCap_StopsNewUnits(t *testing.T) {
	for _, tt := range []struct {
		size Size
		want int // with a medium adventurer, who counts 2
	}{
		{SizeSmall, 18},
		{SizeMedium, 9},
		{SizeLarge, 9},
		{SizeVeryLarge, 3},
	} {
		t.Run(tt.size.String(), func(t *testing.T) {
			g := newBossGame(t)
			unit := g.entities.units[startUnit]
			unit.Size = tt.size
			g.entities.units[startUnit] = unit
			// Enough start points that only the cap can stop a unit.
			var starts []image.Point
			for i := range tilesPerLayer {
				if p := tileAt(i); g.levels.current.board.SpritePath(p) && !g.boss.holds(p) {
					starts = append(starts, p)
				}
			}

			g.levels.current.Starts = starts[:1]
			g.startLevel()
			g.levels.current.Starts = starts
			for range 3 {
				g.sendWave()
			}
			if len(g.units) != tt.want {
				t.Errorf("got %d units from waves, want %d", len(g.units), tt.want)
			}

			g.startLevel()
			if len(g.units) != tt.want {
				t.Errorf("got %d units at the start of a map, want %d", len(g.units), tt.want)
			}

			// With room again, the next wave fills it.
			g.units = g.units[1:]
			g.crowd = NewCrowd(g.levels.current.board, g.player, g.units)
			g.sendWave()
			if len(g.units) != tt.want {
				t.Errorf("got %d units after one left, want %d", len(g.units), tt.want)
			}
		})
	}
}
