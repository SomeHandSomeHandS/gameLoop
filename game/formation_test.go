package game

import (
	"image"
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

	for i, want := range []offset{{0, rowTop}, {-6, rowBottom}, {6, rowBottom}} {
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
					if dx < spacing*width && dy < rowBottom-rowTop {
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

func TestArrange_PositionOneIsInFront(t *testing.T) {
	tile := image.Pt(5, 5)
	g := skirmishGame(t, 10, image.Pt(9, 9), image.Pt(9, 9), image.Pt(9, 9))
	units := unitsOn(tile, SizeMedium, SizeMedium, SizeMedium)
	g.player.x, g.player.y = unitPosition(image.Pt(1, 1))
	for _, u := range units {
		g.addUnit(u)
	}
	army := giveArmy(g.player, CommandStop, units...)
	for turn := range 4 {
		arrangeFully(g.crowd)
		first := army.units[0]
		for _, u := range army.units[1:] {
			if u.shift.y <= first.shift.y {
				t.Errorf("turn %d: position 1 is at %v, not above %v", turn, first.shift, u.shift)
			}
		}
		for _, e := range g.enemies[1:] {
			if e.shift.y >= g.enemies[0].shift.y {
				t.Errorf("enemy in position 1 is at %v, not below %v", g.enemies[0].shift, e.shift)
			}
		}
		g.player.Rotate(1)
		g.player.rotateArmies()
	}

	// So is the first of two, and of each of two armies on one tile.
	giveArmy(g.player, CommandStop, units[2])
	army.units = []*Unit{units[0], units[1]}
	arrangeFully(g.crowd)
	if units[0].shift.y >= units[1].shift.y || units[2].shift.y != units[0].shift.y {
		t.Errorf("two armies are at %v, %v and %v", units[0].shift, units[1].shift, units[2].shift)
	}
	units[2].from, units[2].to = farAway, farAway
	arrangeFully(g.crowd)
	if units[0].shift.y >= units[1].shift.y {
		t.Errorf("the first of two is at %v, not above %v", units[0].shift, units[1].shift)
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
