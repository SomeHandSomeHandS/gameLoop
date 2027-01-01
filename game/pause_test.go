package game

import (
	"image"
	"testing"
)

func TestPause_WaitsAtTheEndOfAnyPhase(t *testing.T) {
	g := newTestGame(t)
	for p := PhaseStart; p <= PhaseEnd; p++ {
		playUntil(t, g, p)
		press(t, g, "P")
		for range 3000 {
			g.playTick(Orders{})
		}
		if g.phases.current != p || !g.phases.held() {
			t.Fatalf("%v: got %v with %d ticks left, want it to wait", p, g.phases.current, g.phases.ticksLeft())
		}
		press(t, g, "P")
		if g.phases.current != p.next() || g.phases.paused {
			t.Errorf("%v: got %v, paused %v after resuming, want the next phase", p, g.phases.current, g.phases.paused)
		}
	}
}

func TestPause_FightsEveryRoundFirst(t *testing.T) {
	// Four enemies apart from each other, each with a unit next to it, are more than one round.
	g := skirmishGame(t, 1000, image.Pt(2, 2), image.Pt(6, 2), image.Pt(10, 2), image.Pt(2, 6))
	for _, e := range g.enemies {
		u := NewUnit(testEntity, e.on.Add(image.Pt(1, 0)))
		u.Health = 1000
		g.addUnit(u)
	}
	g.battle = newBattle(1, highRoll, g.player, g.units, g.enemies)
	g.phases = PhaseLoop{current: PhaseCombat}
	press(t, g, "P")
	for range 3000 {
		g.playTick(Orders{})
	}
	if g.phases.current != PhaseCombat || g.battle.rounds != 2 || len(g.battle.fought) != 4 {
		t.Errorf("in %v with %d fights in %d rounds, want all 4 in 2", g.phases.current, len(g.battle.fought), g.battle.rounds)
	}
}

func TestPause_RecruitingAndOrdersGoOn(t *testing.T) {
	g := newTestGame(t)
	g.enemies, g.units = nil, nil
	g.crowd = NewCrowd(g.levels.current.board, g.player, nil)
	start := g.levels.current.Starts[0]
	u := NewUnit(g.entities.units[startUnit], start)
	g.addUnit(u)
	army := giveArmy(g.player, CommandStop, u)
	playUntil(t, g, PhaseMain)
	press(t, g, "P")
	for !g.phases.held() {
		g.playTick(Orders{})
	}
	if u.to != start {
		t.Fatal("a stopped army moved")
	}

	// It still has its tiles for this phase. Resuming while it walks lets it finish its step.
	press(t, g, "4")
	if army.command != CommandMarch || u.arrived() {
		t.Fatal("the army didn't set off while the phase waited")
	}
	g.playTick(Orders{})
	press(t, g, "P")
	for g.phases.current == PhaseMain {
		g.playTick(Orders{})
	}
	if !u.arrived() || u.to == start {
		t.Errorf("unit is at %v, %v on its way to %v, want it on that tile", u.x, u.y, u.to)
	}

	playUntil(t, g, PhaseStandby)
	g.start = &start
	press(t, g, "P")
	for !g.phases.held() {
		g.playTick(Orders{})
	}
	before := len(g.units)
	press(t, g, "Walker")
	if len(g.units) != before+1 {
		t.Error("couldn't recruit while the phase waited")
	}
}

func TestSkip_ComesToTheSameAsPlaying(t *testing.T) {
	type state struct {
		x, y float64
		// health is what the health bar shows.
		health int
	}
	states := func(g *Game) []state {
		var all []state
		for _, m := range g.crowd.members {
			e := m.entity()
			all = append(all, state{e.x, e.y, e.shownHealth()})
		}
		return all
	}
	played := newGameOn(t, "simple layer")
	t.Chdir("game")
	skipped := newGameOn(t, "simple layer")
	hurt := false
	for range 10 * len(phases) {
		p := played.phases.current
		playUntil(t, played, p.next())
		press(t, skipped, "K")
		if skipped.phases != played.phases {
			t.Fatalf("skipping %v led to %+v, want %+v", p, skipped.phases, played.phases)
		}
		want, got := states(played), states(skipped)
		if len(got) != len(want) {
			t.Fatalf("turn %d, %v: %d are left, want %d", played.phases.number(), p, len(got), len(want))
		}
		for i := range got {
			// playUntil leaves out the animations, which the health bars wait for. Skipping plays them.
			want[i].health = played.crowd.members[i].entity().healthLeft()
			hurt = hurt || want[i].health < played.crowd.members[i].entity().Health
			if got[i] != want[i] {
				t.Errorf("turn %d, %v: got %+v, want %+v", played.phases.number(), p, got[i], want[i])
			}
		}
	}
	if !hurt {
		t.Error("nobody fought")
	}
}

func TestSkip_EndsAPausedPhase(t *testing.T) {
	g := newTestGame(t)
	playUntil(t, g, PhaseMain)
	press(t, g, "P")
	press(t, g, "K")
	if g.phases.current != PhaseCombat || g.phases.paused {
		t.Errorf("got %v, paused %v, want combat, not paused", g.phases.current, g.phases.paused)
	}
}

func TestSkip_ShowsTheBattleAfterwards(t *testing.T) {
	g := newTestGame(t)
	playUntil(t, g, PhaseSecond)
	if g.shownBattle() != nil {
		t.Error("the stats show after a battle that was played")
	}
	playUntil(t, g, PhaseCombat)
	press(t, g, "K")
	if g.phases.current != PhaseSecond || g.shownBattle() == nil {
		t.Errorf("no stats in %v after skipping combat", g.phases.current)
	}
	playUntil(t, g, PhaseEnd)
	if g.shownBattle() != nil {
		t.Error("the stats still show in the end phase")
	}
}

func TestSkip_SkirmishWaits(t *testing.T) {
	g := skirmishGame(t, 1000, image.Pt(6, 5))
	playUntil(t, g, PhaseStandby)
	g.playTick(attackAt(g.enemies[0]))
	if len(g.skirmishes) != 1 {
		t.Fatal("no skirmish started")
	}
	hurt := g.player.hurt
	press(t, g, "K")
	if g.phases.current != PhaseMain || g.player.hurt != hurt || len(g.skirmishes) != 1 {
		t.Errorf("in %v, lost %d health with %d skirmishes, want main, 0 and 1", g.phases.current, g.player.hurt-hurt, len(g.skirmishes))
	}
}

func TestSkip_StopsWhenTheAdventurerFalls(t *testing.T) {
	g := skirmishGame(t, 1000, image.Pt(6, 5))
	playUntil(t, g, PhaseMain)
	g.player.hurt = g.player.Health - 1
	g.enemies[0].Strength = 50
	press(t, g, "K")
	press(t, g, "K")
	if g.mode != ModeDefeat {
		t.Errorf("mode is %v in %v, want defeat", g.mode, g.phases.current)
	}
}

func TestPause_IsOffOnANewMap(t *testing.T) {
	g := newTestGame(t)
	press(t, g, "P")
	press(t, g, "N")
	if g.phases.paused {
		t.Error("still paused")
	}
}

func TestTimeLeft_Paused(t *testing.T) {
	g := newTestGame(t)
	playUntil(t, g, PhaseStandby)
	g.phases.paused = true
	if got, want := g.timeLeft(), "Pauses in 3.0 s"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	for range phases[PhaseStandby].ticks {
		g.playTick(Orders{})
	}
	if got, want := g.timeLeft(), "Main on Resume"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
