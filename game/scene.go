package game

// scene is an entity's part in a battle: its attacks, and how it takes the hits. It only
// shows what already happened, and changes no rules.
type scene struct {
	playing bool
	// tick is how many ticks have been played.
	tick int
	// attacks and impacts are what happens to the entity, in order.
	attacks []attackCue
	impacts []impactCue
	// falls is whether the entity falls at the end.
	falls bool
	// facing is where the entity looks meanwhile. Afterwards it turns back to
	// Entity.facing.
	facing Dir
	// unseen is the health lost in the battle that the health bar doesn't show yet.
	unseen int
	// flinchTicks is how much of a flinch is left to show.
	flinchTicks int
	// clinkTicks is how much longer to show that the armor stopped a hit.
	clinkTicks int
}

// attackCue is an attack by the entity, starting at a tick of the scene.
type attackCue struct {
	start  int
	anim   animation
	facing Dir
}

// impactCue is a hit on the entity landing at a tick of the scene.
type impactCue struct {
	at int
	// damage is the health lost. It can be 0 when others hit at the same time.
	damage int
	// clink is whether the armor stopped the hit.
	clink bool
}

var attackTicks = attackAnimations[0].ticks()

// setScenes shows every attack at the time of its step, and lets the target take the hit
// once the attack is over. Fights of a later round show at the same time as those of the
// first.
func setScenes(turn int, strikes []strike) {
	// What is left from before, if anything, is over.
	for _, s := range strikes {
		for _, e := range []*Entity{s.attacker.entity(), s.target} {
			e.scene = scene{playing: true, facing: e.facing}
		}
	}
	for _, s := range strikes {
		e, start := s.attacker.entity(), s.step*stepTicks
		number := len(e.scene.attacks)
		e.scene.attacks = append(e.scene.attacks, attackCue{
			start:  start,
			anim:   attackAnimations[(turn+s.attacker.position+number)%len(attackAnimations)],
			facing: e.facingTo(s.target),
		})
		if s.hit {
			t := &s.target.scene
			t.impacts = append(t.impacts, impactCue{at: start + attackTicks, damage: s.damage, clink: s.clink})
			t.unseen += s.damage
			t.falls = s.target.healthLeft() <= 0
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

// attacking returns the attack that shows now, or nil.
func (s *scene) attacking() *attackCue {
	for i := range s.attacks {
		if a := &s.attacks[i]; a.start <= s.tick && s.tick < a.start+attackTicks {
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

// playScene advances the scene by one tick, and reports whether there was any left to
// play. The entity stands still when there is nothing to show. Whoever has fallen stays on
// the last frame.
func (e *Entity) playScene() bool {
	s := &e.scene
	s.clinkTicks = max(0, s.clinkTicks-1)
	if !s.playing {
		return false
	}
	for _, i := range s.impacts {
		if i.at != s.tick {
			continue
		}
		s.unseen -= i.damage
		if i.clink {
			s.clinkTicks = clinkDuration
		} else {
			s.flinchTicks = hurtAnimation.ticks()
		}
	}
	last := s.lastCue()
	if a := s.attacking(); a != nil {
		// A flinch waits until the attack is over.
		s.facing = a.facing
		e.anim, e.tick = a.anim, s.tick-a.start
	} else if s.falls && s.tick >= last {
		e.anim, e.tick = fallAnimation, min(s.tick-last, fallAnimation.ticks()-1)
	} else if s.flinchTicks > 0 {
		e.anim, e.tick = hurtAnimation, hurtAnimation.ticks()-s.flinchTicks
		s.flinchTicks--
	} else if s.tick >= last {
		s.playing = false
		return false
	} else {
		e.anim, e.tick = idleAnimation, s.tick
	}
	s.tick++
	return true
}

// shownHealth returns the health to show on the health bar, which drops only when the
// entity is seen taking the hit.
func (e *Entity) shownHealth() int {
	return e.healthLeft() + e.scene.unseen
}
