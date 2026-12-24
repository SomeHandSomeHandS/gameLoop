package game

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
	PhaseStandby: {"Standby", 5},
	PhaseMain:    {"Main", 5},
	PhaseCombat:  {"Combat", 5},
	PhaseSecond:  {"Second", 5},
	PhaseEnd:     {"End", 5},
}

func (p Phase) String() string {
	return phases[p].name
}

// next returns the phase after p, going from the last one back to the first.
func (p Phase) next() Phase {
	return (p + 1) % Phase(len(phases))
}

// PhaseLoop keeps track of the current phase. The zero value is at the beginning
// of the start phase.
type PhaseLoop struct {
	current Phase
	// tick is how many ticks of the current phase have passed.
	tick int
}

// Update moves the loop on one tick, to the next phase once the current one has
// had all its ticks.
func (l *PhaseLoop) Update() {
	l.tick++
	if l.tick >= phases[l.current].ticks {
		l.current, l.tick = l.current.next(), 0
	}
}
