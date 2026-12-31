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
	// pairings are set when the fight starts. Only those whose opponent falls get another.
	pairings []*pairing
}

// pairing is someone in a fight with the opponent that they attack. The adventurer has none,
// as the player decides when it attacks, and whom.
type pairing struct {
	attacker ranked
	// target changes only when it falls, or is an adventurer who walks away.
	target ranked
	// by is the line in the battle stats that the attacks count for.
	by *side
	// attacks is how often the attacker has attacked in this fight.
	attacks int
}

// strike is what one attack comes to.
type strike struct {
	attacker, target ranked
	// by is the line in the battle stats that it counts for, or nil outside a battle.
	by *side
	// hit is whether it got through the defense. If not, it does no damage.
	hit bool
	// clink is whether it hit, but the armor stopped all of the damage.
	clink bool
	// crit is whether it hit with the highest strength roll or above. The armor can still stop it.
	crit   bool
	damage int
}

// strike rolls for one attack. It changes nobody.
func (roll roller) strike(attacker, target ranked, by *side) strike {
	s := strike{attacker: attacker, target: target, by: by}
	if roll.hits(attacker.entity().Stats, target.entity().Stats) {
		s.hit = true
		s.damage, s.crit = roll.damage(attacker.entity().Stats, target.entity().Stats)
		s.clink = s.damage == 0
	}
	return s
}

// land has all these attacks happen at the same time: whoever falls has still attacked.
func land(strikes []strike) {
	for i := range strikes {
		s := &strikes[i]
		s.damage = s.target.entity().lose(s.damage)
		if s.by != nil {
			s.by.count(*s)
		}
	}
	addToScenes(strikes)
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

// lock gives everyone who is standing the opponent for their position. They keep it
// until that opponent falls.
func (f *fight) lock() {
	f.pairings = append(f.pairUp(f.side, f.members), f.pairUp(f.foeSide, f.foes)...)
}

// pairUp returns the pairings of one of the armies against the other.
func (f *fight) pairUp(by *side, attackers []ranked) []*pairing {
	var pairings []*pairing
	for _, a := range attackers {
		if _, ok := a.occupant.(*Adventurer); ok || !a.standing() {
			continue
		}
		p := &pairing{attacker: a, by: by}
		if target, ok := opponent(a.position, f.against(p)); ok {
			p.target = target
			pairings = append(pairings, p)
		}
	}
	return pairings
}

// against returns those in the other army whom the attacker of p can hit now.
func (f *fight) against(p *pairing) []ranked {
	if p.by == f.side {
		return f.foes
	}
	return slices.DeleteFunc(slices.Clone(f.members), f.left)
}

// left reports whether m is an adventurer who isn't next to any enemy of the fight anymore. All
// others stay where they are during a fight.
func (f *fight) left(m ranked) bool {
	_, ok := m.occupant.(*Adventurer)
	return ok && !slices.ContainsFunc(f.foes, func(e ranked) bool { return e.standing() && facing(m, e) })
}

// canHit reports whether the opponent of p is still there and standing.
func (f *fight) canHit(p *pairing) bool {
	return p.target.standing() && !f.left(p.target)
}

// join has an adventurer take part in a fight that goes on already.
func (f *fight) join(a ranked) {
	if !slices.ContainsFunc(f.members, func(m ranked) bool { return m.entity() == a.entity() }) {
		f.members = append(f.members, a)
	}
}

// replaceMissing gives everyone whose opponent has fallen or left the next one, by the same
// rule as at the start. If nobody is left, they keep the one they had.
func (f *fight) replaceMissing() {
	for _, p := range f.pairings {
		if f.canHit(p) {
			continue
		}
		if next, ok := opponent(p.attacker.position, f.against(p)); ok {
			p.target = next
		}
	}
}

// play rolls for the attacks of those whose turn it is in this fight, in one step. It changes
// nobody, so that fights with the same army can run at the same time.
func (f *fight) play(turns map[*Entity]*pairing, roll roller) []strike {
	var strikes []strike
	for _, p := range f.pairings {
		if turns[p.attacker.entity()] == p {
			strikes = append(strikes, roll.strike(p.attacker, p.target, p.by))
		}
	}
	return strikes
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

// startRound starts the next fights that are still valid, up to maxFights at once. It
// returns false if there are none left.
func (b *battle) startRound() bool {
	b.round, b.waiting = nextRound(b.waiting)
	for _, f := range b.round {
		f.lock()
	}
	b.fought = append(b.fought, b.round...)
	if len(b.round) == 0 {
		return false
	}
	b.rounds++
	return true
}

// play plays one step of combat for the fights of the round, and returns the attacks. They
// still have to land. Every fight rolls in its own goroutine.
func (b *battle) play(step int) []strike {
	for _, f := range b.round {
		f.replaceMissing()
	}
	turns := b.turns(step)
	reports := make([][]strike, len(b.round))
	var wg sync.WaitGroup
	for i, f := range b.round {
		wg.Add(1)
		go func() {
			defer wg.Done()
			reports[i] = f.play(turns, b.roll)
		}()
	}
	wg.Wait()
	for e, p := range turns {
		p.attacks++
		b.attacks[e]++
	}
	return slices.Concat(reports...)
}

// turns picks whom everyone attacks in a step, out of those they are paired with in the round.
// The attacks of a combat phase are for all of someone's fights together, so they take
// turns between those. Whoever has no attack in this step, none left at all, or nobody left
// to attack, isn't in it.
func (b *battle) turns(step int) map[*Entity]*pairing {
	turns := map[*Entity]*pairing{}
	for _, f := range b.round {
		for _, p := range f.pairings {
			e := p.attacker.entity()
			// recovery is left over from a skirmish just before.
			if e.healthLeft() <= 0 || e.recovery > 0 || !f.canHit(p) ||
				!e.AttackSpeed.attacksIn(step) || b.attacks[e] >= e.AttackSpeed.attacks() {
				continue
			}
			if next := turns[e]; next == nil || p.attacks < next.attacks {
				turns[e] = p
			}
		}
	}
	return turns
}

// fightWith returns the fight of the round that an enemy is in, or nil.
func (b *battle) fightWith(e *Entity) *fight {
	for _, f := range b.round {
		if slices.ContainsFunc(f.foes, func(r ranked) bool { return r.entity() == e }) {
			return f
		}
	}
	return nil
}
