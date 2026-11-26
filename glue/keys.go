package main

import (
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
)

// LÖVE's names for keys (love.keyboard's KeyConstant), as Hög's callbacks
// give them and Hog.Keyboard.isDown takes them: "a", "1", "space",
// "return", "escape", "up", "lshift", "f1".
var hog_keys = func() map[string]ebiten.Key {
	m := map[string]ebiten.Key{
		"space": ebiten.KeySpace, "return": ebiten.KeyEnter, "escape": ebiten.KeyEscape,
		"backspace": ebiten.KeyBackspace, "tab": ebiten.KeyTab, "delete": ebiten.KeyDelete,
		"insert": ebiten.KeyInsert, "home": ebiten.KeyHome, "end": ebiten.KeyEnd,
		"pageup": ebiten.KeyPageUp, "pagedown": ebiten.KeyPageDown,
		"up": ebiten.KeyArrowUp, "down": ebiten.KeyArrowDown, "left": ebiten.KeyArrowLeft, "right": ebiten.KeyArrowRight,
		"lshift": ebiten.KeyShiftLeft, "rshift": ebiten.KeyShiftRight,
		"lctrl": ebiten.KeyControlLeft, "rctrl": ebiten.KeyControlRight,
		"lalt": ebiten.KeyAltLeft, "ralt": ebiten.KeyAltRight,
		"lgui": ebiten.KeyMetaLeft, "rgui": ebiten.KeyMetaRight,
		"capslock": ebiten.KeyCapsLock,
		"-":        ebiten.KeyMinus, "=": ebiten.KeyEqual, "[": ebiten.KeyBracketLeft, "]": ebiten.KeyBracketRight,
		"\\": ebiten.KeyBackslash, ";": ebiten.KeySemicolon, "'": ebiten.KeyQuote, "`": ebiten.KeyBackquote,
		",": ebiten.KeyComma, ".": ebiten.KeyPeriod, "/": ebiten.KeySlash,
	}
	letters := []ebiten.Key{
		ebiten.KeyA, ebiten.KeyB, ebiten.KeyC, ebiten.KeyD, ebiten.KeyE, ebiten.KeyF, ebiten.KeyG,
		ebiten.KeyH, ebiten.KeyI, ebiten.KeyJ, ebiten.KeyK, ebiten.KeyL, ebiten.KeyM, ebiten.KeyN,
		ebiten.KeyO, ebiten.KeyP, ebiten.KeyQ, ebiten.KeyR, ebiten.KeyS, ebiten.KeyT, ebiten.KeyU,
		ebiten.KeyV, ebiten.KeyW, ebiten.KeyX, ebiten.KeyY, ebiten.KeyZ,
	}
	for i, k := range letters {
		m[string(rune('a'+i))] = k
	}
	digits := []ebiten.Key{
		ebiten.KeyDigit0, ebiten.KeyDigit1, ebiten.KeyDigit2, ebiten.KeyDigit3, ebiten.KeyDigit4,
		ebiten.KeyDigit5, ebiten.KeyDigit6, ebiten.KeyDigit7, ebiten.KeyDigit8, ebiten.KeyDigit9,
	}
	for i, k := range digits {
		m[string(rune('0'+i))] = k
	}
	fs := []ebiten.Key{
		ebiten.KeyF1, ebiten.KeyF2, ebiten.KeyF3, ebiten.KeyF4, ebiten.KeyF5, ebiten.KeyF6,
		ebiten.KeyF7, ebiten.KeyF8, ebiten.KeyF9, ebiten.KeyF10, ebiten.KeyF11, ebiten.KeyF12,
	}
	for i, k := range fs {
		m["f"+strconv.Itoa(i+1)] = k
	}
	return m
}()

var hog_keyNames = func() map[ebiten.Key]string {
	m := map[ebiten.Key]string{}
	for n, k := range hog_keys {
		m[k] = n
	}
	return m
}()

// A key LÖVE has no name for is called by Ebitengine's.
func hog_keyName(k ebiten.Key) string {
	if n, ok := hog_keyNames[k]; ok {
		return n
	}
	return k.String()
}
