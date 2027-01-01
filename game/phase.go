package game

import "math"

// Phase is one part of a turn. The game goes through the phases in order, then
// starts again from the first.
type Phase int

const (
	PhaseStart Phase = iota
	PhaseStandby
	PhaseMain
	PhaseCombat
	PhaseSecond
	PhaseEnd
)

// phases sets each phase's name and how many ticks it lasts, at least 1. There
// are 60 ticks a second.
var phases = [...]struct {
	name  string
	ticks int
}{
	PhaseStart:   {"Start", 5},
	PhaseStandby: {"Standby", 180},
	// Walking a tile takes 16 ticks divided by the speed, so a much shorter main
	// phase leaves no time to use up everyone's tiles.
	PhaseMain: {"Main", 120},
	// The last part is for those who fall at the end.
	PhaseCombat: {"Combat", combatSteps*stepTicks + 48},
	// This is the second main phase, in which queued units come in too. Units don't move in it.
	PhaseSecond: {"Second main", 120},
	PhaseEnd:    {"End", 5},
}

const (
	// combatSteps is how many steps the combat phase has for attacks. It is enough for 8 at
	// normal attack speed.
	combatSteps = 48
	// stepTicks is how many ticks one of them takes. The fastest entities have to be able to
	// attack and flinch before their next attack.
	stepTicks = 8
)

func (p Phase) String() string {
	return phases[p].name
}

// next returns the phase after p, going from the last one back to the first.
func (p Phase) next() Phase {
	return (p + 1) % Phase(len(phases))
}

// tilesPerSpeed is how many tiles an entity can move in one main phase for each
// point of speed.
const tilesPerSpeed = 2

// tilesPerTurn returns how many whole tiles someone with this speed can move in
// one main phase. Even the slowest can move one.
func tilesPerTurn(speed float64) float64 {
	return max(1, math.Floor(speed*tilesPerSpeed))
}

// PhaseLoop keeps track of the current phase. The zero value is at the beginning
// of the start phase.
type PhaseLoop struct {
	current Phase
	// tick is how many ticks of the current phase have passed.
	tick int
	// turn is how many times the loop has been through all the phases.
	turn int
	// paused is whether the current phase waits at its last tick instead of ending.
	paused bool
}

// starting reports whether this is the first tick of the current phase.
func (l *PhaseLoop) starting() bool {
	return l.tick == 0
}

// number returns which turn it is, counting from 1. A turn is once through all the
// phases.
func (l *PhaseLoop) number() int {
	return l.turn + 1
}

// step returns which step of the combat phase begins in this tick. It returns false in between,
// and once all steps are over.
func (l *PhaseLoop) step() (int, bool) {
	step := l.tick / stepTicks
	return step, l.tick%stepTicks == 0 && step < combatSteps
}

// restart goes back to the first tick of the current phase.
func (l *PhaseLoop) restart() {
	l.tick = 0
}

// ticksLeft returns how many ticks of the current phase are left, with this one.
func (l *PhaseLoop) ticksLeft() int {
	return phases[l.current].ticks - l.tick
}

// ending reports whether this is the last tick of the current phase. A paused phase has none.
func (l *PhaseLoop) ending() bool {
	return l.ticksLeft() == 1 && !l.paused
}

// held reports whether the current phase is over but for its last tick, and waits because it is
// paused.
func (l *PhaseLoop) held() bool {
	return l.ticksLeft() == 1 && l.paused
}

// resume lets the current phase end again, but not before it has had at least ticks more.
func (l *PhaseLoop) resume(ticks int) {
	l.paused = false
	l.tick = min(l.tick, max(0, phases[l.current].ticks-ticks))
}

// Update moves the loop on one tick, to the next phase once the current one has
// had all its ticks.
func (l *PhaseLoop) Update() {
	if l.held() {
		return
	}
	l.tick++
	if l.tick >= phases[l.current].ticks {
		l.current, l.tick = l.current.next(), 0
		if l.current == PhaseStart {
			l.turn++
		}
	}
}
