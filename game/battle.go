package game

import (
	"fmt"
	"image/color"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// battle is all the fights of one combat phase, with a line of stats for each side.
type battle struct {
	turn int
	// waiting are the fights still to come, and fought are the finished ones.
	waiting, fought []*fight
	// rounds is how many times a group of fights ran at once.
	rounds int

	// army is the adventurer with its units, and unrecruited is all the other units.
	army, unrecruited side
	// boss and enemies are the other side: the boss, and everyone else.
	boss, enemies side

	friends []ranked
	loners  []*Unit
	foes    []*Enemy

	roll roller
	// attacks is how often everyone has attacked so far, in all their fights.
	attacks map[*Entity]int
}

// newBattle finds all the valid fights, without starting them. Units that nobody has
// recruited, and enemies, are in an army with those they stand together with.
func newBattle(turn int, roll roller, a *Adventurer, units []*Unit, enemies []*Enemy) *battle {
	b := &battle{
		turn:        turn,
		army:        side{name: a.Name + "'s army"},
		unrecruited: side{name: "Unrecruited"},
		enemies:     side{name: "Enemies"},
		friends:     a.ranks(),
		foes:        enemies,
		roll:        roll,
		attacks:     map[*Entity]int{},
	}
	for _, u := range units {
		if u.leader == nil {
			b.loners = append(b.loners, u)
		}
	}
	foes := enemyArmies(enemies)
	b.findFights(&b.army, b.friends, foes)
	for _, army := range armiesOf(b.loners) {
		b.findFights(&b.unrecruited, army, foes)
	}
	return b
}

// findFights puts every valid fight between one army and the enemy armies in line. Only
// those who made it to a tile next to the other army take part, at the position they have
// in their own.
func (b *battle) findFights(s *side, army []ranked, foes [][]ranked) {
	for _, foe := range foes {
		f := &fight{side: s, foeSide: b.foeSide(foe[0].occupant.(*Enemy))}
		for _, m := range army {
			if slices.ContainsFunc(foe, func(e ranked) bool { return facing(m, e) }) {
				f.members = append(f.members, m)
			}
		}
		for _, e := range foe {
			if slices.ContainsFunc(army, func(m ranked) bool { return facing(m, e) }) {
				f.foes = append(f.foes, e)
			}
		}
		if f.valid() {
			b.waiting = append(b.waiting, f)
		}
	}
}

// foeSide returns the line in the stats that an enemy belongs to.
func (b *battle) foeSide(e *Enemy) *side {
	if e.boss {
		return &b.boss
	}
	return &b.enemies
}

// run plays all the fights, up to maxFights at once. The next ones are picked only
// when the whole round is finished. Then it adds up the health of each side. All of
// that happens at once, and the scenes show it afterwards.
func (b *battle) run() {
	var strikes []strike
	for {
		var round []*fight
		round, b.waiting = nextRound(b.waiting)
		if len(round) == 0 {
			break
		}
		strikes = append(strikes, b.runRound(round)...)
		b.fought = append(b.fought, round...)
		b.rounds++
	}
	setScenes(b.turn, strikes)

	for _, m := range b.friends {
		b.army.add(m.entity())
	}
	for _, m := range b.loners {
		b.unrecruited.add(m.entity())
	}
	for _, e := range b.foes {
		s := b.foeSide(e)
		if e.boss {
			s.name = e.Name
		}
		s.add(&e.Entity)
	}
}

// title says how many fights there were, such as "Turn 3: 4 fights in 2 rounds".
func (b *battle) title() string {
	switch {
	case len(b.fought) == 0:
		return fmt.Sprintf("Turn %d: no fights", b.turn)
	case len(b.fought) == 1:
		return fmt.Sprintf("Turn %d: 1 fight", b.turn)
	case b.rounds == 1:
		return fmt.Sprintf("Turn %d: %d fights at once", b.turn, len(b.fought))
	}
	return fmt.Sprintf("Turn %d: %d fights in %d rounds", b.turn, len(b.fought), b.rounds)
}

// side adds up a group of entities in a battle.
type side struct {
	name    string
	members int
	// strikes is how often the group attacked, and hits is how many of those got through.
	strikes, hits int
	// damage is how much health the group took from its targets.
	damage int
	// health is what the group has left after the battle, out of fullHealth.
	health, fullHealth int
}

// add counts an entity in, with the health it has now.
func (s *side) add(e *Entity) {
	s.members++
	s.health += e.healthLeft()
	s.fullHealth += e.Health
}

// count adds an attack by someone in the group.
func (s *side) count(a strike) {
	s.strikes++
	if a.hit {
		s.hits++
	}
	s.damage += a.damage
}

func (s side) String() string {
	return battleLine(s.name, fmt.Sprintf("%d/%d", s.hits, s.strikes), fmt.Sprint(s.damage), fmt.Sprintf("%d/%d", s.health, s.fullHealth))
}

// battleLine sets out one line of the battle stats in columns. A long name is cut off.
func battleLine(name, hits, damage, health string) string {
	return fmt.Sprintf("%-12.12s %5s %6s %11s", name, hits, damage, health)
}

// lines returns the battle stats to show, without the sides that nobody was on.
func (b *battle) lines() []string {
	header := battleLine("Battle", "Hits", "Damage", "HP left")
	lines := []string{fmt.Sprintf("%-*s", len(header), b.title()), header}
	for _, s := range []side{b.army, b.unrecruited, b.boss, b.enemies} {
		if s.members > 0 {
			lines = append(lines, s.String())
		}
	}
	return lines
}

// draw shows the battle stats at the bottom of the screen.
func (b *battle) draw(screen *ebiten.Image) {
	// These are the size of a character that DebugPrint draws.
	const charWidth, lineHeight = 6, 16
	const margin = 4
	lines := b.lines()
	width, height := len(lines[0])*charWidth+2*margin, len(lines)*lineHeight+margin
	left, top := (screenWidth-width)/2, screenHeight-height-margin
	vector.FillRect(screen, float32(left), float32(top), float32(width), float32(height), color.RGBA{A: 200}, false)
	ebitenutil.DebugPrintAt(screen, strings.Join(lines, "\n"), left+margin, top)
}
