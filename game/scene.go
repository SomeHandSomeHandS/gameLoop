package game

// scene is an entity's part in a battle: its attacks, and how it takes the hits. It only
// shows what already happened, and changes no rules.
type scene struct {
	// beats are what the entity does in each exchange of attacks. They all take beatTicks,
	// so that everyone in the battle stays in step.
	beats []beat
	// tick is how many ticks have been played.
	tick int
	// facing is where the entity looks meanwhile. Afterwards it turns back to
	// Entity.facing.
	facing Dir
	// unseen is the health lost in the battle that the health bar doesn't show yet.
	unseen int
	// clinkTicks is how much longer to show that the armor stopped a hit.
	clinkTicks int
}

// beat is one exchange of attacks as seen from one entity: first it attacks, then it
// flinches or falls. It stands still for whatever it doesn't do.
type beat struct {
	attack *animation
	facing Dir
	// reaction is nil if nothing hurt the entity.
	reaction *animation
	// damage is the health lost.
	damage int
	// clink is whether the armor stopped a hit.
	clink bool
}

var (
	attackTicks = attackAnimations[0].ticks()
	beatTicks   = attackTicks + hurtAnimation.ticks()
)

// beat returns the beat for an exchange, adding the ones up to it if they are missing.
func (s *scene) beat(exchange int) *beat {
	for len(s.beats) <= exchange {
		s.beats = append(s.beats, beat{})
	}
	return &s.beats[exchange]
}

// setScenes shows every exchange of attacks in turn: everyone attacks at the same time, and
// then those who were hurt flinch. Whoever fell does so in the last one they had a part in.
// Fights of a later round show at the same time as those of the first.
func setScenes(turn int, strikes []strike) {
	// What is left from before, if anything, is over.
	for _, s := range strikes {
		for _, e := range []*Entity{s.attacker.entity(), s.target} {
			e.scene = scene{facing: e.facing}
		}
	}
	for _, s := range strikes {
		e := s.attacker.entity()
		if b := e.scene.beat(s.exchange); b.attack == nil {
			b.attack = &attackAnimations[(turn+s.attacker.position+s.exchange)%len(attackAnimations)]
			b.facing = e.facingTo(s.target)
		}
		if s.clink {
			s.target.scene.beat(s.exchange).clink = true
		} else if s.hit {
			b := s.target.scene.beat(s.exchange)
			b.reaction = &hurtAnimation
			b.damage += s.damage
			s.target.scene.unseen += s.damage
		}
	}
	for _, s := range strikes {
		if e := s.target; e.healthLeft() <= 0 {
			e.scene.beats[len(e.scene.beats)-1].reaction = &fallAnimation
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

// playScene advances the scene by one tick, and reports whether there was any left to
// play. Whoever has fallen stays on the last frame.
func (e *Entity) playScene() bool {
	s := &e.scene
	s.clinkTicks = max(0, s.clinkTicks-1)
	if len(s.beats) == 0 {
		return false
	}
	last := len(s.beats) - 1
	falling := s.beats[last].reaction == &fallAnimation
	if s.tick >= len(s.beats)*beatTicks && !falling {
		s.beats = nil
		return false
	}
	// A fall takes longer than its beat, and nothing comes after it.
	number := min(s.tick/beatTicks, last)
	b, tick := &s.beats[number], s.tick-number*beatTicks
	if tick == attackTicks {
		s.unseen -= b.damage
		if b.clink {
			s.clinkTicks = clinkDuration
		}
	}
	switch {
	case tick < attackTicks && b.attack != nil:
		s.facing = b.facing
		e.anim, e.tick = *b.attack, tick
	case tick >= attackTicks && b.reaction != nil:
		e.anim, e.tick = *b.reaction, min(tick-attackTicks, b.reaction.ticks()-1)
	default:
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
