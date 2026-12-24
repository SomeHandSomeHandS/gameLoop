package game

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type Dir int

const (
	DirUp Dir = iota
	DirRight
	DirDown
	DirLeft
)

type mouseState int

const (
	mouseStateNone mouseState = iota
	mouseStatePressing
	mouseStateSettled
)

type touchState int

const (
	touchStateNone touchState = iota
	touchStatePressing
	touchStateSettled
	touchStateInvalid
)

type Input struct {
	mouseState    mouseState
	mouseInitPosX int
	mouseInitPosY int
	mouseDir      Dir

	touches       []ebiten.TouchID
	touchState    touchState
	touchID       ebiten.TouchID
	touchInitPosX int
	touchInitPosY int
	touchLastPosX int
	touchLastPosY int
	touchDir      Dir
}

// NewInput generates a new Input object.
func NewInput() (*Input, error) {
	return &Input{}, nil
}

// Orders is what the player tells the adventurer and its army to do in one tick.
type Orders struct {
	// dir is only set while walking, and command while commanding.
	dir     Dir
	walking bool

	recruit bool

	command    Command
	commanding bool
}

// Orders returns the orders for the keys pressed in this tick.
func (i *Input) Orders() Orders {
	var o Orders
	o.dir, o.walking = i.Dir()
	o.recruit = shouldRecruit(inpututil.IsKeyJustPressed)
	o.command, o.commanding = pressedCommand(inpututil.IsKeyJustPressed)
	return o
}

// Dir returns the direction currently held down.
// Dir returns false if no direction is held.
func (i *Input) Dir() (Dir, bool) {
	if dir, ok := heldDir(inpututil.KeyPressDuration); ok {
		return dir, true
	}
	if i.mouseState == mouseStateSettled {
		return i.mouseDir, true
	}
	if i.touchState == touchStateSettled {
		return i.touchDir, true
	}
	return 0, false
}

// heldDir returns the direction of the held arrow key. If several are held, the
// most recently pressed one wins, so a new key turns the character at once.
// pressDuration returns how many ticks a key has been held, or 0 if it is up.
func heldDir(pressDuration func(ebiten.Key) int) (Dir, bool) {
	arrowKeys := []struct {
		key ebiten.Key
		dir Dir
	}{
		{ebiten.KeyArrowUp, DirUp},
		{ebiten.KeyArrowLeft, DirLeft},
		{ebiten.KeyArrowRight, DirRight},
		{ebiten.KeyArrowDown, DirDown},
	}

	var dir Dir
	shortest := 0
	for _, a := range arrowKeys {
		d := pressDuration(a.key)
		if d > 0 && (shortest == 0 || d < shortest) {
			dir, shortest = a.dir, d
		}
	}
	return dir, shortest > 0
}

func shouldEndGame(isPressed func(ebiten.Key) bool) bool {
	return isPressed(ebiten.KeyE)
}

func shouldRecruit(isPressed func(ebiten.Key) bool) bool {
	return isPressed(ebiten.KeyR)
}

// commandKeys are the keys that give the army each command.
var commandKeys = map[ebiten.Key]Command{
	ebiten.KeyDigit1: CommandFollowBehind,
	ebiten.KeyDigit2: CommandFollowInFront,
	ebiten.KeyDigit3: CommandStop,
	ebiten.KeyDigit4: CommandMarch,
}

// pressedCommand returns the army command whose key was just pressed, if any.
func pressedCommand(isPressed func(ebiten.Key) bool) (Command, bool) {
	for key, command := range commandKeys {
		if isPressed(key) {
			return command, true
		}
	}
	return 0, false
}

// blockedTileClick returns the tile that was just right-clicked, to block or open.
func blockedTileClick() (image.Point, bool) {
	if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		return image.Point{}, false
	}
	x, y := ebiten.CursorPosition()
	if x < 0 || y < 0 {
		return image.Point{}, false
	}
	return image.Pt(x/tileSize, y/tileSize), true
}

func (g *Game) isKeyJustPressed() bool {
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		return true
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return true
	}
	g.touchIDs = inpututil.AppendJustPressedTouchIDs(g.touchIDs[:0])
	if len(g.touchIDs) > 0 {
		return true
	}
	g.gamepadIDs = ebiten.AppendGamepadIDs(g.gamepadIDs[:0])
	for _, g := range g.gamepadIDs {
		if ebiten.IsStandardGamepadLayoutAvailable(g) {
			if inpututil.IsStandardGamepadButtonJustPressed(g, ebiten.StandardGamepadButtonRightBottom) {
				return true
			}
			if inpututil.IsStandardGamepadButtonJustPressed(g, ebiten.StandardGamepadButtonRightRight) {
				return true
			}
		} else {
			// The button 0/1 might not be A/B buttons.
			if inpututil.IsGamepadButtonJustPressed(g, ebiten.GamepadButton0) {
				return true
			}
			if inpututil.IsGamepadButtonJustPressed(g, ebiten.GamepadButton1) {
				return true
			}
		}
	}
	return false
}
