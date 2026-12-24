package game

// scene is an entity's part in a battle: its attack, and then how it takes the hits. It
// only shows what already happened, and changes no rules.
type scene struct {
	// anims are the animations to play, one after the other, with the current one first.
	anims []animation
	// facing is where the entity looks meanwhile. Afterwards it turns back to
	// Entity.facing.
	facing Dir
	// unseen is the health lost in the battle that the health bar doesn't show yet.
	unseen int
}

// setScenes lets everyone attack once, and then flinch or fall if they were hit, however
// many fights they were in.
func setScenes(turn int, hits []hit) {
	for _, h := range hits {
		e := h.attacker.entity()
		if len(e.scene.anims) > 0 {
			continue
		}
		attack := attackAnimations[(turn+h.attacker.position)%len(attackAnimations)]
		e.scene = scene{anims: []animation{attack}, facing: e.facingTo(h.target)}
	}
	for _, h := range hits {
		h.target.scene.unseen += h.damage
	}
	reacting := map[*Entity]bool{}
	for _, h := range hits {
		if e := h.target; !reacting[e] {
			reacting[e] = true
			reaction := hurtAnimation
			if e.healthLeft() <= 0 {
				reaction = fallAnimation
			}
			e.scene.anims = append(e.scene.anims, reaction)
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
	if len(s.anims) == 0 {
		return false
	}
	switch {
	case e.anim != s.anims[0]:
		e.anim, e.tick = s.anims[0], 0
	case e.tick+1 < e.anim.ticks():
		e.tick++
	case e.anim == fallAnimation:
		// Nothing comes after this.
	default:
		s.anims = s.anims[1:]
		if len(s.anims) == 0 {
			return false
		}
		e.anim, e.tick = s.anims[0], 0
	}
	if e.anim == hurtAnimation || e.anim == fallAnimation {
		s.unseen = 0
	}
	return true
}

// shownHealth returns the health to show on the health bar, which drops only when the
// entity is seen taking the hit.
func (e *Entity) shownHealth() int {
	return e.healthLeft() + e.scene.unseen
}
