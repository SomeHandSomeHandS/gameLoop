package game

// scene is an entity's part in a fight: its attacks, and how it takes the hits. It only
// shows what already happened, and changes no rules.
type scene struct {
	// playing is from the first attack by or on the entity until all of it has shown. For
	// someone who falls, it never ends.
	playing bool
	// tick is how many ticks have been played.
	tick int
	// attacks and impacts are what happens to the entity, in order.
	attacks []attackCue
	impacts []impactCue
	// falls is whether the entity falls at the end.
	falls bool
	// unseen is the health lost that the health bar doesn't show yet.
	unseen int
	// flinchTicks is how much of a flinch is left to show.
	flinchTicks int

	// These go on from one scene to the next.

	// clinkTicks is how much longer to show that the armor stopped a hit.
	clinkTicks int
	// critTicks is how much longer to show that a hit was a crit.
	critTicks int
	// swings is how many attacks the entity has shown.
	swings int
}

// attackCue is an attack by the entity, starting at a tick of the scene.
type attackCue struct {
	start int
	anim  animation
}

// impactCue is a hit on the entity landing at a tick of the scene.
type impactCue struct {
	at int
	// damage is the health lost. It can be 0 when others hit at the same time.
	damage int
	// clink is whether the armor stopped the hit.
	clink bool
	// crit is whether the hit had the highest strength roll or above.
	crit bool
}

var attackTicks = attackAnimations[0].ticks()

// addToScenes shows the attacks from now on, and lets the targets take the hits once the
// attacks are over. The attackers turn to their targets.
func addToScenes(strikes []strike) {
	for _, s := range strikes {
		for _, e := range []*Entity{s.attacker.entity(), s.target.entity()} {
			if !e.scene.playing {
				e.scene = scene{
					playing:    true,
					clinkTicks: e.scene.clinkTicks,
					critTicks:  e.scene.critTicks,
					swings:     e.scene.swings,
				}
			}
		}
	}
	for _, s := range strikes {
		e, target := s.attacker.entity(), s.target.entity()
		e.facing = e.facingTo(target)
		e.scene.attacks = append(e.scene.attacks, attackCue{
			start: e.scene.tick,
			anim:  attackAnimations[(s.attacker.position+e.scene.swings)%len(attackAnimations)],
		})
		e.scene.swings++
		if s.hit {
			t := &target.scene
			t.impacts = append(t.impacts, impactCue{at: t.tick + attackTicks, damage: s.damage, clink: s.clink, crit: s.crit})
			t.unseen += s.damage
			t.falls = target.healthLeft() <= 0
		}
	}
}

// facingTo returns which way e looks to see other. Straight above or below, it doesn't
// turn.
func (e *Entity) facingTo(other *Entity) Dir {
	x, _ := e.feet()
	otherX, _ := other.feet()
	switch {
	case otherX < x:
		return DirLeft
	case otherX > x:
		return DirRight
	}
	return e.facing
}

// attacking returns the attack that shows at a tick, or nil.
func (s *scene) attacking(tick int) *attackCue {
	for i := range s.attacks {
		if a := &s.attacks[i]; a.start <= tick && tick < a.start+attackTicks {
			return a
		}
	}
	return nil
}

// lastCue returns the tick by which all attacks are over and all hits have landed.
func (s *scene) lastCue() int {
	last := 0
	for _, a := range s.attacks {
		last = max(last, a.start+attackTicks)
	}
	for _, i := range s.impacts {
		last = max(last, i.at)
	}
	return last
}

// playScene advances the scene by one tick, and reports whether it shows anything. If not, the
// entity stands or moves as usual. Whoever has fallen stays on the last frame.
func (e *Entity) playScene() bool {
	s := &e.scene
	s.clinkTicks = max(0, s.clinkTicks-1)
	s.critTicks = max(0, s.critTicks-1)
	if !s.playing {
		return false
	}
	tick := s.tick
	for _, i := range s.impacts {
		if i.at != tick {
			continue
		}
		s.unseen -= i.damage
		if i.crit {
			s.critTicks = critDuration
		}
		if i.clink {
			s.clinkTicks = clinkDuration
		} else {
			s.flinchTicks = hurtAnimation.ticks()
		}
	}
	s.tick++
	last := s.lastCue()
	if a := s.attacking(tick); a != nil {
		// A flinch waits until the attack is over.
		e.anim, e.tick = a.anim, tick-a.start
		return true
	}
	if s.falls && tick >= last {
		e.anim, e.tick = fallAnimation, min(tick-last, fallAnimation.ticks()-1)
		return true
	}
	if s.flinchTicks > 0 {
		e.anim, e.tick = hurtAnimation, hurtAnimation.ticks()-s.flinchTicks
		s.flinchTicks--
		return true
	}
	s.playing = tick < last
	return false
}

// shownHealth returns the health to show on the health bar, which drops only when the
// entity is seen taking the hit.
func (e *Entity) shownHealth() int {
	return e.healthLeft() + e.scene.unseen
}
