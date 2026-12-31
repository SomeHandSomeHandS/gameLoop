package game

import (
	"image"
	"image/color"
	"maps"
	"math"
	"testing"
)

func arrangeFully(c *Crowd) {
	for range 2 * tileSize {
		c.arrange()
	}
}

func TestArrange_Triangle(t *testing.T) {
	tile := image.Pt(5, 5)
	units := unitsOn(tile, SizeMedium, SizeMedium, SizeMedium)
	c := NewCrowd(testLevel(nil).board, adventurerOn(farAway), units)
	arrangeFully(c)

	for i, want := range []offset{{0, rowBack}, {-6, rowFront}, {6, rowFront}} {
		if units[i].shift != want {
			t.Errorf("unit %d is at %v, want %v", i, units[i].shift, want)
		}
	}
	for _, u := range units {
		checkStandingOn(t, u, tile)
	}

	// The last one left goes back to the middle.
	for _, u := range units[1:] {
		u.from, u.to = farAway, farAway
	}
	arrangeFully(c)
	if units[0].shift != (offset{}) {
		t.Errorf("unit alone on its tile is at %v, want the middle", units[0].shift)
	}
}

// TestArrange_NobodyOnTopOfAnother tries every group that fits on a tile.
func TestArrange_NobodyOnTopOfAnother(t *testing.T) {
	groups := 0
	var try func(group []Size, smallest Size, space float64)
	try = func(group []Size, smallest Size, space float64) {
		for size := smallest; size <= SizeVeryLarge; size++ {
			if space+size.space() > defaultCapacity {
				continue
			}
			next := append(append([]Size{}, group...), size)
			groups++
			units := unitsOn(image.Pt(5, 5), next...)
			arrangeFully(NewCrowd(testLevel(nil).board, adventurerOn(farAway), units))
			for i, a := range units {
				for _, b := range units[:i] {
					// Those side by side show most of their width, and those behind
					// show at least their head.
					dx, dy := math.Abs(a.shift.x-b.shift.x), math.Abs(a.shift.y-b.shift.y)
					width := standingWidth * min(a.Size.scale(), b.Size.scale())
					if dx < spacing*width && dy < rowFront-rowBack {
						t.Errorf("%v: %v at %v is on top of %v at %v", next, a.Size, a.shift, b.Size, b.shift)
					}
				}
			}
			try(next, size, space+size.space())
		}
	}
	try(nil, SizeVerySmall, 0)
	if groups < 10 {
		t.Fatalf("only tried %d groups", groups)
	}
}

func TestArrange_AdventurerStepsAsideOnlyWhenStanding(t *testing.T) {
	tile := image.Pt(5, 5)
	a := adventurerOn(tile)
	a.x += 5
	x := a.x
	u := NewUnit(testEntity, tile)
	c := NewCrowd(testLevel(nil).board, a, []*Unit{u})
	arrangeFully(c)
	ax, _ := a.drawnFeet()
	ux, _ := u.drawnFeet()
	if ux-ax != spacing*standingWidth {
		t.Errorf("drawn %v apart, want %v", ux-ax, spacing*standingWidth)
	}
	if a.x != x {
		t.Errorf("adventurer moved from %v to %v", x, a.x)
	}

	a.moving = true
	arrangeFully(c)
	if a.shift != (offset{}) {
		t.Errorf("walking adventurer is drawn %v away from where it is", a.shift)
	}
}

func TestArrange_AdventurerAloneStandsInTheMiddle(t *testing.T) {
	tile := image.Pt(5, 5)
	a := adventurerOn(tile)
	middleX, middleY := a.feet()
	a.x, a.y = a.x+7, a.y-3
	arrangeFully(NewCrowd(testLevel(nil).board, a, nil))
	if x, y := a.drawnFeet(); x != middleX || y != middleY {
		t.Errorf("drawn at %v, %v, want %v, %v", x, y, middleX, middleY)
	}
}

func TestStartLevel_EveryoneIsInPlace(t *testing.T) {
	g := newBossGame(t)
	before := map[*Entity]offset{}
	for _, m := range g.crowd.members {
		before[m.entity()] = m.entity().shift
	}
	g.crowd.arrange()
	for e, shift := range before {
		if e.shift != shift {
			t.Errorf("%s still moves from %v to %v", e.Name, shift, e.shift)
		}
	}
	if !g.levels.current.board.SpritePath(g.player.tile()) {
		t.Errorf("adventurer starts off the path at %v", g.player.tile())
	}
}

func TestOccupiedColors(t *testing.T) {
	g := newBossGame(t)
	fallen := g.units[0]
	fallen.hurt = fallen.Health
	got := g.crowd.occupiedColors()
	want := map[image.Point]color.Color{
		g.player.tile(): friendlyTileColor,
		g.boss.on:       enemyTileColor,
		{X: 7, Y: 6}:    enemyTileColor,
	}
	for _, u := range g.units[1:] {
		want[u.to] = friendlyTileColor
	}
	if !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestArrange_SlidesWithoutJumping(t *testing.T) {
	units := unitsOn(image.Pt(5, 5), SizeMedium, SizeMedium)
	c := NewCrowd(testLevel(nil).board, adventurerOn(farAway), units)
	c.arrange()
	if got := units[0].shift; math.Abs(got.x) != slideSpeed {
		t.Errorf("moved %v in one tick, want %v", got.x, slideSpeed)
	}
}

func TestDrawOrder(t *testing.T) {
	front, back := NewUnit(testEntity, image.Pt(5, 9)), NewUnit(testEntity, image.Pt(5, 2))
	a := adventurerOn(image.Pt(5, 5))
	got := NewCrowd(testLevel(nil).board, a, []*Unit{front, back}).drawOrder()
	if got[0] != occupant(back) || got[1] != occupant(a) || got[2] != occupant(front) {
		t.Error("not drawn from the top of the screen to the bottom")
	}
}
