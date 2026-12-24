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

// pairing is someone in a fight with the opponent that they attack.
type pairing struct {
	attacker ranked
	// target changes only when it falls.
	target *Entity
	// targets is the other army.
	targets []ranked
	// by is the line in the battle stats that the attacks count for.
	by *side
	// attacks is how often the attacker has attacked in this fight.
	attacks int
}

// strike is what one attack comes to.
type strike struct {
	*pairing
	// target is who was attacked, as the pairing's can change afterwards.
	target *Entity
	// exchange is when it happens. Everyone's first attacks in a round of fights are
	// exchange 0, the second ones are 1, and so on.
	exchange int
	// hit is whether it got through the defense. If not, it does no damage.
	hit bool
	// clink is whether it hit, but the armor stopped all of the damage.
	clink  bool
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

// lock gives everyone who is standing the opponent for their position. They keep it
// until that opponent falls.
func (f *fight) lock() {
	f.pairings = append(pairUp(f.side, f.members, f.foes), pairUp(f.foeSide, f.foes, f.members)...)
}

// pairUp returns the pairings of one army against the other.
func pairUp(by *side, attackers, targets []ranked) []*pairing {
	var pairings []*pairing
	for _, a := range attackers {
		if !a.standing() {
			continue
		}
		if target := opponent(a.position, targets); target != nil {
			pairings = append(pairings, &pairing{attacker: a, target: target, targets: targets, by: by})
		}
	}
	return pairings
}

// replaceFallen gives everyone whose opponent has fallen the next one, by the same rule as
// at the start. If nobody is left, they keep the fallen one.
func (f *fight) replaceFallen() {
	for _, p := range f.pairings {
		if p.target.healthLeft() > 0 {
			continue
		}
		if next := opponent(p.attacker.position, p.targets); next != nil {
			p.target = next
		}
	}
}

// exchange rolls for the attacks of those whose turn it is in this fight. It changes
// nobody, so that fights with the same army can run at the same time.
func (f *fight) exchange(number int, turns map[*Entity]*pairing, roll roller) []strike {
	var strikes []strike
	for _, p := range f.pairings {
		attacker := p.attacker.entity()
		if turns[attacker] != p {
			continue
		}
		s := strike{pairing: p, target: p.target, exchange: number}
		if roll.hits(attacker.Stats, p.target.Stats) {
			s.hit, s.damage = true, roll.damage(attacker.Stats, p.target.Stats)
			s.clink = s.damage == 0
		}
		strikes = append(strikes, s)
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

// runRound runs the fights at the same time, one exchange of attacks after the other,
// until nobody has an attack left that they can use. In each exchange, every fight rolls
// in its own goroutine. Once all are finished, everyone who was hit loses health, in the
// order of the fights, so whoever falls has still attacked in that exchange. It returns
// all the attacks, with the damage they really did.
func (b *battle) runRound(round []*fight) []strike {
	for _, f := range round {
		f.lock()
	}
	var all []strike
	for number := 0; ; number++ {
		for _, f := range round {
			f.replaceFallen()
		}
		turns := b.turns(round)
		if len(turns) == 0 {
			return all
		}
		reports := make([][]strike, len(round))
		var wg sync.WaitGroup
		for i, f := range round {
			wg.Add(1)
			go func() {
				defer wg.Done()
				reports[i] = f.exchange(number, turns, b.roll)
			}()
		}
		wg.Wait()
		strikes := slices.Concat(reports...)
		for i := range strikes {
			s := &strikes[i]
			s.damage = s.target.lose(s.damage)
			s.attacks++
			b.attacks[s.attacker.entity()]++
			s.by.count(*s)
		}
		all = append(all, strikes...)
	}
}

// turns picks whom everyone attacks next, out of those they are paired with in the round.
// The attacks of a combat phase are for all of someone's fights together, so they take
// turns between those. Whoever has none left, or nobody left to attack, isn't in it.
func (b *battle) turns(round []*fight) map[*Entity]*pairing {
	turns := map[*Entity]*pairing{}
	for _, f := range round {
		for _, p := range f.pairings {
			e := p.attacker.entity()
			if e.healthLeft() <= 0 || p.target.healthLeft() <= 0 || b.attacks[e] >= e.AttackSpeed.attacks() {
				continue
			}
			if next := turns[e]; next == nil || p.attacks < next.attacks {
				turns[e] = p
			}
		}
	}
	return turns
}
