package game

import (
	"slices"
	"sync"
)

// maxFights is how many fights can go on at the same time. The others wait for the
// next round.
const maxFights = 3

// fight is one army against one enemy army, however many are in them. A boss is an army
// of one.
type fight struct {
	// side and foeSide are the armies' lines in the battle stats.
	side, foeSide *side
	// members and foes are those who take part: everyone in the armies who stood next to
	// someone of the other one when the fight was found.
	members, foes []ranked
}

// hit is what one hit comes to, before anyone loses health.
type hit struct {
	attacker ranked
	// by is the line in the battle stats that the damage counts for.
	by     *side
	target *Entity
	damage int
}

// valid reports whether the armies still have someone standing next to an enemy who is
// standing too.
func (f *fight) valid() bool {
	return slices.ContainsFunc(f.members, func(m ranked) bool {
		return m.standing() && slices.ContainsFunc(f.foes, func(e ranked) bool {
			return e.standing() && facing(m, e)
		})
	})
}

// run lets everyone hit once, at the opponent for their position. It only reads, so that
// fights with the same army can run at the same time.
func (f *fight) run() []hit {
	return append(volley(f.side, f.members, f.foes), volley(f.foeSide, f.foes, f.members)...)
}

// volley returns the hits of one army on the other.
func volley(by *side, attackers, targets []ranked) []hit {
	var hits []hit
	for _, a := range attackers {
		if !a.standing() {
			continue
		}
		if target := opponent(a.position, targets); target != nil {
			hits = append(hits, hit{a, by, target, damage(a.entity().Stats, target.Stats)})
		}
	}
	return hits
}

// nextRound takes up to maxFights fights that are still valid from the waiting ones, and
// returns them with those left waiting. Fights that are no longer valid are dropped.
func nextRound(waiting []*fight) (round, rest []*fight) {
	for _, f := range waiting {
		if !f.valid() {
			continue
		}
		if len(round) < maxFights {
			round = append(round, f)
		} else {
			rest = append(rest, f)
		}
	}
	return round, rest
}

// runRound runs the fights at the same time, each in its own goroutine. Once all are
// finished, everyone who was hit loses health, in the order of the fights. It returns
// all the hits, with the damage they really did.
func runRound(round []*fight) []hit {
	reports := make([][]hit, len(round))
	var wg sync.WaitGroup
	for i, f := range round {
		wg.Add(1)
		go func() {
			defer wg.Done()
			reports[i] = f.run()
		}()
	}
	wg.Wait()
	landed := slices.Concat(reports...)
	for i, h := range landed {
		landed[i].damage = h.target.lose(h.damage)
		h.by.damage += landed[i].damage
	}
	return landed
}
