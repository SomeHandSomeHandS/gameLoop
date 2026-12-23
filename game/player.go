package game

import "github.com/hajimehoshi/ebiten/v2"

// animation is a run of frames along one row of the sprite sheet.
type animation struct {
	row           int
	frames        int
	ticksPerFrame int
}

var (
	idleAnimation = animation{row: 0, frames: 13, ticksPerFrame: 8}
	runAnimation  = animation{row: 1, frames: 8, ticksPerFrame: 6}
)

// bodyWidth is twice the distance from a frame's left edge to the middle of the
// adventurer's body, which sits left of the frame's center. Mirroring across it
// keeps the body in place when the adventurer turns around.
const bodyWidth = 28

// frameAt returns the column to show after the given number of ticks, looping
// back to the first frame at the end of the row.
func (a animation) frameAt(tick int) int {
	return tick / a.ticksPerFrame % a.frames
}

// Player is an adventurer on the map.
type Player struct {
	adventurer Adventurer

	// x and y are the top-left corner of the sprite's frame, in screen pixels,
	// before scaling it to the adventurer's size.
	x, y float64

	// facing mirrors the sprite when it is DirLeft. The sheet only has art facing
	// right, so every other direction is drawn unmirrored.
	facing Dir
	// moving selects the run animation instead of the idle one.
	moving bool

	anim animation
	tick int
}

// NewPlayer places an adventurer at x, y, standing idle.
func NewPlayer(adventurer Adventurer, x, y float64) *Player {
	return &Player{adventurer: adventurer, x: x, y: y, facing: DirRight, anim: idleAnimation}
}

// Update advances the animation by one tick, starting over from the first frame
// when the adventurer starts or stops moving.
func (p *Player) Update() {
	anim := idleAnimation
	if p.moving {
		anim = runAnimation
	}
	if anim != p.anim {
		p.anim = anim
		p.tick = 0
		return
	}
	p.tick++
}

// Draw draws the current animation frame at the player's position. Bigger and
// smaller adventurers keep their feet in the same place.
func (p *Player) Draw(screen *ebiten.Image) {
	op := &ebiten.DrawImageOptions{}
	if p.facing == DirLeft {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(bodyWidth, 0)
	}
	scale := p.adventurer.Size.scale()
	op.GeoM.Translate(-bodyWidth/2, -spriteSize)
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(p.x+bodyWidth/2, p.y+spriteSize)
	screen.DrawImage(p.adventurer.sprites.frame(p.anim.row, p.anim.frameAt(p.tick)), op)
}
