package game

import (
	"fmt"
	"image"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
)

// spriteSize is the width and height of one frame.
const spriteSize = 32

// animation is a run of frames along one row of the sprite sheet.
type animation struct {
	row           int
	frames        int
	ticksPerFrame int
}

var (
	idleAnimation = animation{row: 0, frames: 13, ticksPerFrame: 8}
	runAnimation  = animation{row: 1, frames: 8, ticksPerFrame: 6}

	// These play once, in the combat phase. An attack and a fall together have to fit
	// in it.
	attackAnimations = [...]animation{
		{row: 2, frames: 10, ticksPerFrame: 4},
		{row: 3, frames: 10, ticksPerFrame: 4},
		{row: 4, frames: 10, ticksPerFrame: 4},
	}
	hurtAnimation = animation{row: 6, frames: 4, ticksPerFrame: 6}
	fallAnimation = animation{row: 7, frames: 7, ticksPerFrame: 8}
)

// usedAnimations are all the animations that every sprite sheet needs.
var usedAnimations = append(attackAnimations[:], idleAnimation, runAnimation, hurtAnimation, fallAnimation)

// bodyWidth is twice the distance from a frame's left edge to the middle of the
// entity's body, which sits left of the frame's center. Mirroring across it
// keeps the body in place when the entity turns around.
const bodyWidth = 28

// standingWidth is how wide a standing entity is drawn at medium size.
const standingWidth = 16

// frameAt returns the column to show after the given number of ticks, looping
// back to the first frame at the end of the row.
func (a animation) frameAt(tick int) int {
	return tick / a.ticksPerFrame % a.frames
}

// ticks returns how long it takes to play the animation once.
func (a animation) ticks() int {
	return a.frames * a.ticksPerFrame
}

// Sprites is one entity's sprite sheet. All sheets share the same layout,
// with one animation per row.
type Sprites struct {
	spriteImage *ebiten.Image
}

// loadSprites reads a sprite sheet and checks that it has every frame in use.
func loadSprites(path string) (*Sprites, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open sprite sheet: %w", err)
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("decode sprite sheet %q: %w", path, err)
	}
	for _, a := range usedAnimations {
		width, height := a.frames*spriteSize, (a.row+1)*spriteSize
		if size := img.Bounds().Size(); size.X < width || size.Y < height {
			return nil, fmt.Errorf("sprite sheet %q is %dx%d, want at least %dx%d for row %d", path, size.X, size.Y, width, height, a.row)
		}
	}
	return &Sprites{spriteImage: ebiten.NewImageFromImage(img)}, nil
}

// frame returns one frame of the sprite sheet.
func (s *Sprites) frame(row, col int) *ebiten.Image {
	x, y := col*spriteSize, row*spriteSize
	return s.spriteImage.SubImage(image.Rect(x, y, x+spriteSize, y+spriteSize)).(*ebiten.Image)
}
