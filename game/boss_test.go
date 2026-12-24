package game

import (
	"image"
	"path/filepath"
	"slices"
	"testing"
)

// newBossGame returns a game on the house map, at its first tick.
func newBossGame(t *testing.T) *Game {
	t.Helper()
	g := newTestGame(t)
	for g.levels.current.Boss == nil {
		if len(g.levels.next) == 0 {
			t.Fatal("no map has a boss")
		}
		g.levels.setLevel()
	}
	g.startLevel()
	return g
}

func TestBoss_StandsInFrontOfTheDoor(t *testing.T) {
	g := newBossGame(t)
	if g.boss.Size != SizeVeryLarge {
		t.Errorf("boss is %v, want very large", g.boss.Size)
	}
	// The door is in the middle of the house, above the end point.
	if x, _ := g.boss.feet(); x != 128 {
		t.Errorf("boss stands at x=%v, want 128", x)
	}
	if end := g.levels.current.Ends[0]; !g.boss.holds(end) {
		t.Errorf("boss doesn't hold the end point %v", end)
	}
	for _, p := range g.boss.occupied() {
		if g.player.fits(p) {
			t.Errorf("there is room for others on the boss's tile %v", p)
		}
	}
}

func TestBoss_HitFromAroundBothTiles(t *testing.T) {
	for x := 2; x <= 9; x++ {
		for y := 2; y <= 8; y++ {
			p := image.Pt(x, y)
			boss := NewBoss(testEntity, image.Pt(5, 5))
			boss.Health = 10
			fightNow(adventurerOn(p), nil, []*Enemy{boss})
			inReach := p.In(image.Rect(4, 4, 8, 7)) && !boss.holds(p)
			if got := boss.hurt > 0; got != inReach {
				t.Errorf("hit from %v is %v, want %v", p, got, inReach)
			}
		}
	}
}

func TestBoss_HasGuardsInFront(t *testing.T) {
	g := newBossGame(t)
	armies := enemyArmies(g.enemies)
	if len(armies) != 2 || len(armies[1]) != 3 {
		t.Fatalf("got %d enemy armies, want the boss and an army of 3", len(armies))
	}
	for _, r := range armies[1] {
		if r.entity().Size != SizeMedium || !g.boss.touches(r.standsOn()) || r.standsOn().Y <= g.boss.on.Y {
			t.Errorf("guard %d isn't medium and in front of the boss", r.position)
		}
	}

	// Units go for the guards first, and for the boss once they have fallen.
	if want := []image.Point{{X: 7, Y: 7}, {X: 8, Y: 7}}; !slices.Equal(g.route.ends, want) {
		t.Errorf("units head for %v, want %v", g.route.ends, want)
	}
	for _, r := range armies[1] {
		r.entity().hurt = r.entity().Health
	}
	clearFallen(g)
	if want := []image.Point{{X: 7, Y: 6}, {X: 8, Y: 6}}; !slices.Equal(g.route.ends, want) {
		t.Errorf("units head for %v, want %v", g.route.ends, want)
	}
}

// mostUnits returns how many of the start unit the friendly cap leaves room for.
func mostUnits(g *Game) int {
	return (friendlyCap - g.player.Size.count()) / g.entities.units[startUnit].Size.count()
}

func TestBoss_WavesFightUntilHeIsDefeated(t *testing.T) {
	g := newBossGame(t)
	// He has to last long enough for the queue to fill up.
	g.boss.Health = 500
	// Weak hits keep everyone standing, so that the units can be counted.
	g.boss.Strength, g.boss.Attack = 0, 0
	first, waveTurns := len(g.units), g.levels.current.WaveTurns

	most := 0
	for g.boss.healthLeft() > 0 {
		if g.phases.turn > 50 {
			t.Fatalf("boss still has %d health after 50 turns", g.boss.healthLeft())
		}
		hurt := g.boss.hurt
		playUntil(t, g, PhaseSecond)
		most = max(most, g.boss.hurt-hurt)
		waves := 1 + g.phases.turn/waveTurns
		if want := min(waves*first, mostUnits(g)); len(g.units) != want {
			t.Fatalf("turn %d: got %d units, want %d", g.phases.turn, len(g.units), want)
		}
		playUntil(t, g, PhaseStart)
	}
	// Both path tiles in front of him fill up, with no jam in the queue. The others don't
	// reach him.
	if want := 6 * g.units[0].AttackSpeed.attacks() * (g.units[0].Strength - g.boss.Armor); most != want {
		t.Errorf("he lost at most %d in a turn, want %d from six units", most, want)
	}

	// With him gone, no more units come, and the others go on to the door.
	units := len(g.units)
	for range waveTurns * 3 {
		playUntil(t, g, PhaseEnd)
		playUntil(t, g, PhaseStart)
	}
	if len(g.units) != units || slices.Contains(g.enemies, g.boss) {
		t.Errorf("got %d units, want %d and no boss", len(g.units), units)
	}
	door := g.levels.current.Ends[0]
	if !slices.ContainsFunc(g.units, func(u *Unit) bool { return u.from == door && u.to == door }) {
		t.Error("nobody got to the door")
	}
}

func TestSendWave_SkipsFullStarts(t *testing.T) {
	g := newBossGame(t)
	// Very small units fill the start tiles before they get to the friendly cap.
	small := g.entities.units[startUnit]
	small.Size = SizeVerySmall
	g.entities.units[startUnit] = small
	g.levels.current.Starts = g.levels.current.Starts[:1]
	g.startLevel()
	for range 10 {
		g.sendWave()
	}
	if got, want := len(g.units), int(defaultCapacity/SizeVerySmall.space()); got != want {
		t.Fatalf("got %d units, want %d", got, want)
	}
}

func TestLoadLevel_InvalidBoss(t *testing.T) {
	layer := filledLayer(tilesPerLayer, testFloor)
	layer[tileIndex(image.Pt(3, 3))] = testWall
	at := func(x, y int) *image.Point { return &image.Point{X: x, Y: y} }
	for name, level := range map[string]Level{
		"half off the map":     {Boss: at(mapWidth-1, 5)},
		"half in a wall":       {Boss: at(2, 3)},
		"half on a start":      {Boss: at(5, 0), Starts: []image.Point{{X: 6, Y: 0}}},
		"half on an enemy":     {Boss: at(5, 5), Enemies: []image.Point{{X: 6, Y: 5}}},
		"negative wave turns":  {Boss: at(5, 5), WaveTurns: -1},
		"waves without a boss": {WaveTurns: 2},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			level.Layers, level.Ends = [][]int{layer}, []image.Point{{X: 9, Y: 9}}
			writeLevel(t, dir, "level.json", level)
			if _, err := loadLevel(filepath.Join(dir, "level.json"), testTiles); err == nil {
				t.Fatal("expected an error, got nil")
			}
		})
	}
}

// clearFallen takes everyone without health off the map, without waiting for their fall.
func clearFallen(g *Game) {
	for _, m := range g.crowd.members {
		if e := m.entity(); e.healthLeft() <= 0 {
			e.down = 1000
		}
	}
	g.removeFallen()
}
