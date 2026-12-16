package main

// Hog.Joystick: gamepads, as love.joystick's gamepad functions. A gamepad is
// numbered from 1 in the order it was connected; buttons and axes have
// LÖVE's names, on the standard layout (an Xbox pad's: "a" is the bottom
// button of the four on the right).

import (
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

var hog_padButtons = map[string]ebiten.StandardGamepadButton{
	"a": ebiten.StandardGamepadButtonRightBottom, "b": ebiten.StandardGamepadButtonRightRight,
	"x": ebiten.StandardGamepadButtonRightLeft, "y": ebiten.StandardGamepadButtonRightTop,
	"back": ebiten.StandardGamepadButtonCenterLeft, "start": ebiten.StandardGamepadButtonCenterRight,
	"guide":     ebiten.StandardGamepadButtonCenterCenter,
	"leftstick": ebiten.StandardGamepadButtonLeftStick, "rightstick": ebiten.StandardGamepadButtonRightStick,
	"leftshoulder": ebiten.StandardGamepadButtonFrontTopLeft, "rightshoulder": ebiten.StandardGamepadButtonFrontTopRight,
	"dpup": ebiten.StandardGamepadButtonLeftTop, "dpdown": ebiten.StandardGamepadButtonLeftBottom,
	"dpleft": ebiten.StandardGamepadButtonLeftLeft, "dpright": ebiten.StandardGamepadButtonLeftRight,
}

var hog_padButtonNames = func() map[ebiten.StandardGamepadButton]string {
	m := map[ebiten.StandardGamepadButton]string{}
	for n, b := range hog_padButtons {
		m[b] = n
	}
	return m
}()

var hog_padAxes = map[string]ebiten.StandardGamepadAxis{
	"leftx": ebiten.StandardGamepadAxisLeftStickHorizontal, "lefty": ebiten.StandardGamepadAxisLeftStickVertical,
	"rightx": ebiten.StandardGamepadAxisRightStickHorizontal, "righty": ebiten.StandardGamepadAxisRightStickVertical,
}

// the gamepads connected, in order, kept up to date by each update
var hog_pads []ebiten.GamepadID

func hog_updatePads() {
	hog_pads = ebiten.AppendGamepadIDs(hog_pads[:0])
}

func hog_pad(n int) (ebiten.GamepadID, bool) {
	if n < 1 || n > len(hog_pads) || !ebiten.IsStandardGamepadLayoutAvailable(hog_pads[n-1]) {
		return 0, false
	}
	return hog_pads[n-1], true
}

func hog_getJoystickCount() int { return len(hog_pads) }

func hog_gamepadName(n int) string {
	if n < 1 || n > len(hog_pads) {
		return ""
	}
	return ebiten.GamepadName(hog_pads[n-1])
}

func hog_isGamepadDown(n int, button string) bool {
	id, ok := hog_pad(n)
	b, known := hog_padButtons[button]
	return ok && known && ebiten.IsStandardGamepadButtonPressed(id, b)
}

// The names of the buttons the gamepad has held, in order, for Hog.Play.
func hog_heldButtons(n int) []string {
	var names []string
	if id, ok := hog_pad(n); ok {
		for name, b := range hog_padButtons {
			if ebiten.IsStandardGamepadButtonPressed(id, b) {
				names = append(names, name)
			}
		}
	}
	slices.Sort(names)
	return names
}

// From -1 to 1, 0 at rest; the triggers from 0 to 1.
func hog_getGamepadAxis(n int, axis string) float64 {
	id, ok := hog_pad(n)
	if !ok {
		return 0
	}
	switch axis {
	case "triggerleft":
		return ebiten.StandardGamepadButtonValue(id, ebiten.StandardGamepadButtonFrontBottomLeft)
	case "triggerright":
		return ebiten.StandardGamepadButtonValue(id, ebiten.StandardGamepadButtonFrontBottomRight)
	}
	if a, known := hog_padAxes[axis]; known {
		return ebiten.StandardGamepadAxisValue(id, a)
	}
	return 0
}

// The buttons that went down and up since the last update, with the
// number of their gamepad.
type hog_padEvent struct {
	pad    int
	button string
}

func hog_padChanges() (pressed, released []hog_padEvent) {
	for i, id := range hog_pads {
		if !ebiten.IsStandardGamepadLayoutAvailable(id) {
			continue
		}
		for b, name := range hog_padButtonNames {
			if inpututil.IsStandardGamepadButtonJustPressed(id, b) {
				pressed = append(pressed, hog_padEvent{i + 1, name})
			}
			if inpututil.IsStandardGamepadButtonJustReleased(id, b) {
				released = append(released, hog_padEvent{i + 1, name})
			}
		}
	}
	return
}
