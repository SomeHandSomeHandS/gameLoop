package game

import "math"

// togglePause pauses the current phase, or resumes it. A paused phase goes on as usual until its
// time is up, and then waits, with everything that it allows still possible.
func (g *Game) togglePause() {
	if g.phases.paused {
		g.phases.resume(g.stepTicksLeft())
	} else {
		g.phases.paused = true
	}
}

// stepTicksLeft returns how many ticks it takes until every unit that is between two tiles in the
// main phase has got to the next one. While paused, units set off without regard to the time left.
func (g *Game) stepTicksLeft() int {
	if g.phases.current != PhaseMain {
		return 0
	}
	ticks := 0
	for _, u := range g.units {
		x, y := unitPosition(u.to)
		distance := math.Abs(x-u.x) + math.Abs(y-u.y)
		ticks = max(ticks, int(math.Ceil(distance/u.pace())))
	}
	return ticks
}

// skipPhase plays the rest of the current phase at once, up to the first tick of the next one. So
// units finish their moves and all the fights are fought, by the same rules as always. o is only for the
// first tick: the adventurer doesn't go on walking or attacking.
func (g *Game) skipPhase(o Orders) {
	if g.phases.paused {
		g.togglePause()
	}
	if b := g.liveBattle(); b != nil {
		b.skipped = true
	}
	g.skipping = true
	defer func() { g.skipping = false }()
	for phase := g.phases.current; g.phases.current == phase && g.mode != ModeDefeat; {
		g.playPhaseTick(o)
		g.animate()
		o = Orders{}
	}
}
