package game

import "testing"

func TestPhaseLoop_GoesThroughPhasesInOrder(t *testing.T) {
	order := []Phase{PhaseStart, PhaseStandby, PhaseMain, PhaseCombat, PhaseSecond, PhaseEnd}

	var l PhaseLoop
	for round := range 3 {
		for _, want := range order {
			for tick := range phases[want].ticks {
				if l.current != want {
					t.Fatalf("round %d, tick %d: expected %v phase, got %v", round, tick, want, l.current)
				}
				l.Update()
			}
		}
	}
}

func TestPhaseLoop_UsesEachPhasesOwnLength(t *testing.T) {
	saved := phases
	t.Cleanup(func() { phases = saved })
	for i := range phases {
		phases[i].ticks = i + 1
	}

	var l PhaseLoop
	for i := range phases {
		for tick := range i + 1 {
			if l.current != Phase(i) {
				t.Fatalf("tick %d: expected %v phase, got %v", tick, Phase(i), l.current)
			}
			l.Update()
		}
	}
	if l.current != PhaseStart {
		t.Fatalf("expected to loop back to the start phase, got %v", l.current)
	}
}
