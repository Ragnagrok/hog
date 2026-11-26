package main

// Hog.Mouse, as love.mouse. Buttons are LÖVE's numbers: 1 left, 2 right,
// 3 middle.

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

var hog_buttons = []ebiten.MouseButton{ebiten.MouseButtonLeft, ebiten.MouseButtonRight, ebiten.MouseButtonMiddle}

func hog_mouseX() float64 {
	x, _ := ebiten.CursorPosition()
	return float64(x)
}

func hog_mouseY() float64 {
	_, y := ebiten.CursorPosition()
	return float64(y)
}

func hog_mouseIsDown(button int) bool {
	return button >= 1 && button <= len(hog_buttons) && ebiten.IsMouseButtonPressed(hog_buttons[button-1])
}

// The buttons that went down and up since the last update.
func hog_mouseChanges() (pressed, released []int) {
	for i, b := range hog_buttons {
		if inpututil.IsMouseButtonJustPressed(b) {
			pressed = append(pressed, i+1)
		}
		if inpututil.IsMouseButtonJustReleased(b) {
			released = append(released, i+1)
		}
	}
	return
}
