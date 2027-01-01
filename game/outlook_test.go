package game

import (
	"image"
	"reflect"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// outlookOf returns whether u has boots and a sword now.
func outlookOf(g *Game, e *Entity) [2]bool {
	o := g.lookAhead()
	return [2]bool{o.marches[e], o.fights[e]}
}

// guardedColumn is columnGame with an enemy on tile at, and the army sent there.
func guardedColumn(t *testing.T, at image.Point, tiles ...image.Point) *Game {
	t.Helper()
	g := columnGame(t, image.Pt(7, 14), tiles...)
	g.enemies = testEnemies(1000, at)
	g.crowd.addEnemies(g.enemies)
	g.playTick(Orders{goal: at, moving: true})
	return g
}

func TestOutlook_SwordOnlyWithinReach(t *testing.T) {
	reach := int(tilesPerTurn(testEntity.Speed))
	enemy := image.Pt(7, 6)
	for name, tt := range map[string]struct {
		steps int
		want  [2]bool
	}{
		"next to it":       {0, [2]bool{false, true}},
		"just in reach":    {reach, [2]bool{true, true}},
		"one tile too far": {reach + 1, [2]bool{true, false}},
	} {
		t.Run(name, func(t *testing.T) {
			g := guardedColumn(t, enemy, enemy.Add(image.Pt(0, 1+tt.steps)))
			unit := &g.units[0].Entity
			if got := outlookOf(g, unit); got != tt.want {
				t.Errorf("before the main phase: got boots and sword %v, want %v", got, tt.want)
			}
			playUntil(t, g, PhaseMain)
			if got := outlookOf(g, unit); got != tt.want {
				t.Errorf("in the main phase: got boots and sword %v, want %v", got, tt.want)
			}
			// What it said comes true.
			playUntil(t, g, PhaseCombat)
			if fought := g.battle != nil && len(g.battle.waiting) > 0; fought != tt.want[1] {
				t.Errorf("the unit is in a fight: %v, want %v", fought, tt.want[1])
			}
			if got := outlookOf(g, unit)[1]; got != tt.want[1] {
				t.Errorf("in combat: got sword %v, want %v", got, tt.want[1])
			}
		})
	}
}

func TestOutlook_BootsUntilTheArmyIsThere(t *testing.T) {
	g := columnGame(t, image.Pt(7, 14), image.Pt(7, 13))
	unit := &g.units[0].Entity
	if got := outlookOf(g, unit); got != [2]bool{} {
		t.Errorf("standing with the adventurer: got boots and sword %v", got)
	}
	g.playTick(Orders{goal: image.Pt(7, 7), moving: true})
	for g.units[0].to.Y > 7 || !g.units[0].arrived() {
		if !outlookOf(g, unit)[0] {
			t.Fatalf("no boots at %v in %v", g.units[0].to, g.phases.current)
		}
		g.playTick(Orders{})
		if g.phases.turn > 5 {
			t.Fatal("the army didn't get there")
		}
	}
	if outlookOf(g, unit)[0] {
		t.Error("still has boots when it is there")
	}
}

func TestOutlook_NewUnitsWaitForStandby(t *testing.T) {
	g := guardedColumn(t, image.Pt(7, 6), image.Pt(7, 8))
	playUntil(t, g, PhaseMain)
	g.units[0].waiting = true
	if got := outlookOf(g, &g.units[0].Entity); got != [2]bool{true, false} {
		t.Errorf("got boots and sword %v, want only boots, for the next turn", got)
	}
}

func TestOutlook_ChangesNothing(t *testing.T) {
	g := guardedColumn(t, image.Pt(7, 5), image.Pt(7, 11), image.Pt(7, 12))
	for range 400 {
		before := make([]Unit, len(g.units))
		for i, u := range g.units {
			before[i] = *u
		}
		army := *g.player.active
		phases := g.phases
		g.lookAhead()
		for i, u := range g.units {
			if before[i].x != u.x || before[i].y != u.y || before[i].to != u.to ||
				before[i].tilesLeft != u.tilesLeft || before[i].moving != u.moving || before[i].army != u.army {
				t.Fatalf("unit %d changed", i)
			}
		}
		if army.settled != g.player.active.settled || army.plan != g.player.active.plan || phases != g.phases {
			t.Fatal("the army or the phase changed")
		}
		g.playTick(Orders{})
	}
}

func TestOutlook_Icons(t *testing.T) {
	a, b := &Entity{}, &Entity{}
	o := outlook{marches: map[*Entity]bool{a: true}, fights: map[*Entity]bool{b: true}}
	for name, tt := range map[string]struct {
		group []*Entity
		want  []*ebiten.Image
	}{
		"marching": {[]*Entity{a}, []*ebiten.Image{bootsImage}},
		"fighting": {[]*Entity{b}, []*ebiten.Image{swordImage}},
		"both":     {[]*Entity{a, b}, []*ebiten.Image{bootsImage, swordImage}},
		"neither":  {[]*Entity{{}}, nil},
	} {
		if got := o.icons(tt.group); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: got %d icons, want %d", name, len(got), len(tt.want))
		}
	}
}
