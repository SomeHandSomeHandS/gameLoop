package game

import (
	"slices"
	"sync"
)

// maxFights is how many fights can go on at the same time. The others wait for the
// next round.
const maxFights = 3

// fight is one army against one enemy that it is next to.
type fight struct {
	// side is the army's line in the battle stats, and members is everyone in it.
	side    *side
	members []occupant
	// foe is the enemy's line in the battle stats.
	foe   *side
	enemy *Enemy
}

// report is what the hits in one fight come to, before anyone loses health.
type report struct {
	// dealt is the damage to the enemy.
	dealt int
	// target is the member that the enemy hits back, and taken is the damage to it.
	target *Entity
	taken  int
}

// valid reports whether the enemy is still standing, with someone from the army who is
// too on a tile next to it.
func (f *fight) valid() bool {
	return f.enemy.healthLeft() > 0 && slices.ContainsFunc(f.members, f.reaches)
}

func (f *fight) reaches(m occupant) bool {
	return m.entity().healthLeft() > 0 && f.enemy.touches(m.standsOn())
}

// run lets each member that reaches the enemy hit it once, while the enemy hits back at
// the one of them with the least health. It only reads, so that fights with the same
// army or enemy can run at the same time.
func (f *fight) run() report {
	var r report
	for _, m := range f.members {
		if !f.reaches(m) {
			continue
		}
		e := m.entity()
		r.dealt += damage(e.Stats, f.enemy.Stats)
		if r.target == nil || e.healthLeft() < r.target.healthLeft() {
			r.target = e
		}
	}
	if r.target != nil {
		r.taken = damage(f.enemy.Stats, r.target.Stats)
	}
	return r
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
// finished, everyone who was hit loses health, in the order of the fights.
func runRound(round []*fight) {
	reports := make([]report, len(round))
	var wg sync.WaitGroup
	for i, f := range round {
		wg.Add(1)
		go func() {
			defer wg.Done()
			reports[i] = f.run()
		}()
	}
	wg.Wait()
	for i, f := range round {
		r := reports[i]
		f.side.damage += f.enemy.lose(r.dealt)
		if r.target != nil {
			f.foe.damage += r.target.lose(r.taken)
		}
	}
}
