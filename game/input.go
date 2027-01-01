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

func (d Dir) opposite() Dir {
	return (d + 2) % 4
}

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

	// recruit adds units close to the adventurer to its army, and newUnit queues one more of
	// the kind that was last queued.
	recruit bool
	newUnit bool

	command    Command
	commanding bool

	// toggleAttached attaches the active army to the adventurer, or detaches it.
	toggleAttached bool

	// rotate turns the units of the active army one place to the right with 1, and to the left
	// with -1.
	rotate int

	// reinforce has the active army take in units from armies next to it, and swap has it swap its
	// front unit with one of them. Each also calls that off.
	reinforce bool
	swap      bool

	// goal is the tile to send the active army to, and only set while moving.
	goal   image.Point
	moving bool

	// target is where on the screen the mouse cursor is, and only set while attacking.
	target    image.Point
	attacking bool

	// togglePause pauses the current phase or resumes it, and skip goes on to the next one.
	togglePause bool
	skip        bool
}

// Orders returns the orders for the keys pressed in this tick.
func (i *Input) Orders() Orders {
	var o Orders
	o.dir, o.walking = i.Dir()
	o.recruit = shouldRecruit(inpututil.IsKeyJustPressed)
	o.newUnit = shouldRecruitNew(inpututil.IsKeyJustPressed)
	o.command, o.commanding = pressedCommand(inpututil.IsKeyJustPressed)
	o.toggleAttached = shouldToggleAttached(inpututil.IsKeyJustPressed)
	o.rotate = pressedRotation(inpututil.IsKeyJustPressed)
	o.reinforce = shouldReinforce(inpututil.IsKeyJustPressed)
	o.swap = shouldSwap(inpututil.IsKeyJustPressed)
	o.goal, o.moving = rightClickedTile()
	o.togglePause = shouldTogglePause(inpututil.IsKeyJustPressed)
	o.skip = shouldSkipPhase(inpututil.IsKeyJustPressed)
	if attackPressed() {
		o.target, o.attacking = image.Pt(ebiten.CursorPosition()), true
	}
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

// heldDir returns the direction of the held WASD or arrow key. If several are held, the
// most recently pressed one wins, so a new key turns the character at once.
// pressDuration returns how many ticks a key has been held, or 0 if it is up.
func heldDir(pressDuration func(ebiten.Key) int) (Dir, bool) {
	dirKeys := []struct {
		key ebiten.Key
		dir Dir
	}{
		{ebiten.KeyArrowUp, DirUp},
		{ebiten.KeyArrowLeft, DirLeft},
		{ebiten.KeyArrowRight, DirRight},
		{ebiten.KeyArrowDown, DirDown},
		{ebiten.KeyW, DirUp},
		{ebiten.KeyA, DirLeft},
		{ebiten.KeyD, DirRight},
		{ebiten.KeyS, DirDown},
	}

	var dir Dir
	shortest := 0
	for _, a := range dirKeys {
		d := pressDuration(a.key)
		if d > 0 && (shortest == 0 || d < shortest) {
			dir, shortest = a.dir, d
		}
	}
	return dir, shortest > 0
}

func shouldEndGame(isPressed func(ebiten.Key) bool) bool {
	return isPressed(ebiten.KeyEscape)
}

func shouldChangeLevel(isPressed func(ebiten.Key) bool) bool {
	return isPressed(ebiten.KeyN)
}

// shouldRetry isn't Space, so that a last attack doesn't start the level over.
func shouldRetry(isPressed func(ebiten.Key) bool) bool {
	return isPressed(ebiten.KeyEnter) || isPressed(ebiten.KeyNumpadEnter)
}

func shouldRecruitNew(isPressed func(ebiten.Key) bool) bool {
	return isPressed(ebiten.KeyShiftLeft) || isPressed(ebiten.KeyShiftRight)
}

func shouldRecruit(isPressed func(ebiten.Key) bool) bool {
	return isPressed(ebiten.KeyR)
}

func shouldToggleAttached(isPressed func(ebiten.Key) bool) bool {
	return isPressed(ebiten.KeyT)
}

func shouldReinforce(isPressed func(ebiten.Key) bool) bool {
	return isPressed(ebiten.KeyF)
}

func shouldSwap(isPressed func(ebiten.Key) bool) bool {
	return isPressed(ebiten.KeyG)
}

// pressedRotation returns 1 to rotate the army to the right, -1 to the left, and 0 for neither.
func pressedRotation(isPressed func(ebiten.Key) bool) int {
	turns := 0
	if isPressed(ebiten.KeyQ) {
		turns--
	}
	if isPressed(ebiten.KeyE) {
		turns++
	}
	return turns
}

func shouldTogglePause(isPressed func(ebiten.Key) bool) bool {
	return isPressed(ebiten.KeyP)
}

func shouldSkipPhase(isPressed func(ebiten.Key) bool) bool {
	return isPressed(ebiten.KeyK)
}

func shouldToggleBlocked(isPressed func(ebiten.Key) bool) bool {
	return isPressed(ebiten.KeyB)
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

// clicked returns where on the screen the mouse button was just pressed, if it was.
func clicked(button ebiten.MouseButton) (image.Point, bool) {
	p := image.Pt(ebiten.CursorPosition())
	return p, inpututil.IsMouseButtonJustPressed(button) && p.X >= 0 && p.Y >= 0
}

// rightClickedTile returns the tile of the map that was just right-clicked, if any was.
func rightClickedTile() (image.Point, bool) {
	p, ok := clicked(ebiten.MouseButtonRight)
	tile := p.Div(tileSize)
	return tile, ok && onMap(tile)
}

// leftClick returns where on the screen the player just clicked or tapped, if they did.
func leftClick() (image.Point, bool) {
	if ids := inpututil.AppendJustPressedTouchIDs(nil); len(ids) > 0 {
		return image.Pt(ebiten.TouchPosition(ids[0])), true
	}
	return clicked(ebiten.MouseButtonLeft)
}

// attackPressed reports whether the player just pressed Space, or a gamepad's A or B.
func attackPressed() bool {
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		return true
	}
	for _, id := range ebiten.AppendGamepadIDs(nil) {
		if ebiten.IsStandardGamepadLayoutAvailable(id) {
			if inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonRightBottom) ||
				inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonRightRight) {
				return true
			}
		} else if inpututil.IsGamepadButtonJustPressed(id, ebiten.GamepadButton0) ||
			inpututil.IsGamepadButtonJustPressed(id, ebiten.GamepadButton1) {
			// The button 0/1 might not be A/B buttons.
			return true
		}
	}
	return false
}
