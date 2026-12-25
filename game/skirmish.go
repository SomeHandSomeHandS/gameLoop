package game

import (
	"image"
	"slices"
)

// skirmish is a fight outside the battle, between the adventurer and an enemy army that the
// player attacked. It lasts for as long as the adventurer stays next to someone of that army,
// in any phase. Nobody else takes part.
type skirmish struct {
	foes []ranked
}

// order has the adventurer attack the enemy next to it that is closest to the mouse cursor, as
// soon as it has recovered from its last attack. A later order replaces one that is still waiting.
// With nobody next to it, it does nothing.
func (g *Game) order(cursor image.Point) {
	if foe, ok := aimedAt(cursor, g.player, g.enemies); ok {
		g.ordered = &foe
	}
}

// playerStrike returns the attack that the player ordered, if it is time for it. If the enemy is
// in a fight of the battle, the adventurer joins that one, and otherwise it starts a skirmish.
// The order is off if the enemy has fallen or the adventurer has walked away from it.
func (g *Game) playerStrike() []strike {
	if g.ordered == nil || g.player.recovery > 0 {
		return nil
	}
	b := g.liveBattle()
	if b != nil && b.attacks[&g.player.Entity] >= g.player.AttackSpeed.attacks() {
		// Like everyone else, it has only so many attacks in one combat phase.
		return nil
	}
	foe, player := *g.ordered, g.player.ranks()[0]
	g.ordered = nil
	if !canAttack(g.player, foe) {
		return nil
	}
	g.player.recovery = g.player.AttackSpeed.pause()

	var by *side
	var joined *fight
	if b != nil {
		b.attacks[&g.player.Entity]++
		by, joined = &b.army, b.fightWith(foe.entity())
	}
	if joined != nil {
		joined.join(player)
	} else {
		g.startSkirmish(foe)
	}
	return []strike{g.roll.strike(player, foe, by)}
}

// startSkirmish starts a skirmish with foe's army, unless there is one already.
func (g *Game) startSkirmish(foe ranked) {
	has := func(army []ranked) bool {
		return slices.ContainsFunc(army, func(e ranked) bool { return e.entity() == foe.entity() })
	}
	if slices.ContainsFunc(g.skirmishes, func(s skirmish) bool { return has(s.foes) }) {
		return
	}
	for _, army := range enemyArmies(g.enemies) {
		if has(army) {
			g.skirmishes = append(g.skirmishes, skirmish{foes: army})
		}
	}
}

// fightBack returns the attacks on the adventurer by the enemies in a skirmish. Everyone next to
// it attacks as often as their attack speed allows, unless they are in the battle. Skirmishes
// that the adventurer has walked away from are over.
func (g *Game) fightBack() []strike {
	g.skirmishes = slices.DeleteFunc(g.skirmishes, func(s skirmish) bool {
		return !slices.ContainsFunc(s.foes, func(foe ranked) bool { return canAttack(g.player, foe) })
	})
	b, player := g.liveBattle(), g.player.ranks()[0]
	var strikes []strike
	for _, s := range g.skirmishes {
		for _, foe := range s.foes {
			e := foe.entity()
			if e.recovery > 0 || !canAttack(g.player, foe) || b != nil && b.fightWith(e) != nil {
				continue
			}
			e.recovery = e.AttackSpeed.pause()
			var by *side
			if b != nil {
				by = b.foeSide(foe.occupant.(*Enemy))
			}
			strikes = append(strikes, g.roll.strike(foe, player, by))
		}
	}
	return strikes
}
