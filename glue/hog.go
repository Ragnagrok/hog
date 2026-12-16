// Hög's side in Go: the game Ebitengine runs, which calls the callbacks a
// Hago program gives it, and what Hog.Graphics, Hog.Keyboard and Hog.Timer
// declare with foreign import go. The hog command copies this file next to
// the main.go hago makes, so it is part of the same package. Hago gives the
// callbacks as Go functions that run the actions they make.
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type hog_game struct {
	width, height int
	update        func(float64)
	draw          func()
	keypressed    func(string)
	keyreleased   func(string)
	mousepressed  func(float64, float64, int)
	mousereleased func(float64, float64, int)
	wheelmoved    func(float64, float64)
	padpressed    func(int, string)
	padreleased   func(int, string)
	quit          func()
	keys          []ebiten.Key
	frame         int
}

// What the callbacks draw on and with, set while they run: Ebitengine
// calls Update and Draw one after the other, never at once. Once a
// callback has failed, the game is over: the window shows why (hog_failure)
// until Escape is pressed or it is closed.
var (
	hog_quitting bool
	hog_start    = time.Now()
	hog_frame    int
	hog_failed   bool
	hog_failure  string
)

func (g *hog_game) Update() error {
	g.frame++
	hog_frame = g.frame
	if hog_failed {
		if hog_quitting || ebiten.IsWindowBeingClosed() || inpututil.IsKeyJustPressed(ebiten.KeyEscape) || hog_pressed(g.frame, "escape") {
			return ebiten.Termination
		}
		return nil
	}
	if hog_quitting || ebiten.IsWindowBeingClosed() {
		return g.end()
	}
	g.keys = inpututil.AppendJustPressedKeys(g.keys[:0])
	for _, k := range g.keys {
		g.keypressed(hog_keyName(k))
	}
	for _, name := range hog_presses[g.frame] {
		if at, ok := strings.CutPrefix(name, "click@"); ok {
			xs, ys, _ := strings.Cut(at, "x")
			x, _ := strconv.ParseFloat(xs, 64)
			y, _ := strconv.ParseFloat(ys, 64)
			g.mousepressed(x, y, 1)
			g.mousereleased(x, y, 1)
		} else {
			g.keypressed(name)
		}
	}
	pressed, released := hog_mouseChanges()
	for _, b := range pressed {
		g.mousepressed(hog_mouseX(), hog_mouseY(), b)
	}
	for _, b := range released {
		g.mousereleased(hog_mouseX(), hog_mouseY(), b)
	}
	if wx, wy := ebiten.Wheel(); wx != 0 || wy != 0 {
		g.wheelmoved(wx, wy)
	}
	hog_updatePads()
	padsDown, padsUp := hog_padChanges()
	for _, e := range padsDown {
		g.padpressed(e.pad, e.button)
	}
	for _, e := range padsUp {
		g.padreleased(e.pad, e.button)
	}
	g.keys = inpututil.AppendJustReleasedKeys(g.keys[:0])
	for _, k := range g.keys {
		g.keyreleased(hog_keyName(k))
	}
	// a fixed step: Update runs TPS times a second
	g.update(1 / float64(ebiten.TPS()))
	if hog_quitting {
		return g.end()
	}
	return nil
}

// The game quits, by Hog.quit or its window being closed: quit runs while
// the window is still open, so that if it fails the window says why.
func (g *hog_game) end() error {
	g.quit()
	if hog_failed {
		return nil
	}
	return ebiten.Termination
}

func (g *hog_game) Draw(screen *ebiten.Image) {
	if !hog_failed {
		hog_beginFrame(screen)
		g.draw()
		hog_screen = nil
	}
	// what draw drew if it failed half way is drawn over
	if hog_failed {
		hog_drawFailure(screen)
	}
	if hog_shotFrame > 0 && g.frame >= hog_shotFrame {
		hog_saveShot(screen)
		hog_quitting = true
	}
}

func (g *hog_game) Layout(int, int) (int, int) { return g.width, g.height }

// love.run: load, then the window until the game quits or it is closed;
// whether a callback failed. Hog.run gives the callbacks inside a try, which
// calls hog_fail if they fail; a failure in load opens the window on why.
func hog_run(title, identity string, width, height int, load func(), update func(float64), draw func(), keypressed func(string), keyreleased func(string), mousepressed func(float64, float64, int), mousereleased func(float64, float64, int), wheelmoved func(float64, float64), padpressed func(int, string), padreleased func(int, string), quit func()) bool {
	hog_identity = identity
	load()
	ebiten.SetWindowTitle(title)
	ebiten.SetWindowSize(width, height)
	// closing the window is seen by Update, which runs quit first
	ebiten.SetWindowClosingHandled(true)
	g := &hog_game{width: width, height: height, update: update, draw: draw, keypressed: keypressed, keyreleased: keyreleased,
		mousepressed: mousepressed, mousereleased: mousereleased, wheelmoved: wheelmoved, padpressed: padpressed, padreleased: padreleased,
		quit: quit}
	// The game runs on this goroutine (Ebitengine's single thread mode), the
	// one Hago called hog_run on: the callbacks run one at a time anyway, and
	// so an exitWith or a failure in one goes on to the Hago code around
	// Hog.run, whose cleanups run.
	if err := ebiten.RunGameWithOptions(g, &ebiten.RunGameOptions{SingleThread: true}); err != nil {
		panic(err.Error())
	}
	return hog_failed
}

func hog_quit() { hog_quitting = true }

// The error screen, as LÖVE's love.errorhandler ----------------------------------------

// A callback failed: why goes to standard error, the sounds stop, and the
// window shows it from now on.
func hog_fail(msg string) {
	fmt.Fprintln(os.Stderr, "error:", msg)
	hog_failed, hog_failure, hog_quitting = true, msg, false
	hog_stopAll()
}

func hog_hasFailed() bool { return hog_failed }

var hog_failureFonts = struct{ title, text *hog_Font }{hog_defaultFont(28), hog_defaultFont(16)}

// Why, in white on blue, in Go's font, whatever the game had set.
func hog_drawFailure(screen *ebiten.Image) {
	screen.Fill(color.RGBA{89, 157, 220, 255})
	w := screen.Bounds().Dx()
	y := 60.0
	put := func(f *hog_Font, s string) {
		for _, line := range hog_wrap(f, s, float64(w-120)) {
			op := &text.DrawOptions{}
			op.GeoM.Translate(60, y)
			text.Draw(screen, line, f.face, op)
			y += hog_textHeight(f)
		}
	}
	put(hog_failureFonts.title, "Error")
	y += 16
	put(hog_failureFonts.text, hog_failure)
	y += 32
	put(hog_failureFonts.text, "Press Escape to quit.")
}

// Hog.Keyboard -------------------------------------------------------------------------

func hog_isDown(name string) bool {
	for _, h := range hog_holds {
		if h.key == name && hog_frame >= h.from && hog_frame <= h.to {
			return true
		}
	}
	k, ok := hog_keys[name]
	return ok && ebiten.IsKeyPressed(k)
}

// The names of the keys held, for Hog.Play: those hog_isDown says are.
func hog_heldKeys() []string {
	var names []string
	for _, k := range inpututil.AppendPressedKeys(nil) {
		names = append(names, hog_keyName(k))
	}
	for _, h := range hog_holds {
		if hog_frame >= h.from && hog_frame <= h.to && !slices.Contains(names, h.key) {
			names = append(names, h.key)
		}
	}
	return names
}

// Hog.Timer ----------------------------------------------------------------------------

func hog_getFPS() int       { return int(math.Round(ebiten.ActualFPS())) }
func hog_getTime() float64  { return time.Since(hog_start).Seconds() }
func hog_getDelta() float64 { return 1 / float64(ebiten.TPS()) }

// For tests: HOG_SCREENSHOT=N:FILE saves what is drawn at update N as a
// PNG and quits; HOG_PRESS=N:KEY,M:KEY gives keypressed those keys at
// those updates, as if they had been pressed; N:click@XxY clicks the left
// button at X, Y; HOG_HOLD=N-M:KEY holds the key from update N to M, for
// Hog.Keyboard.isDown.
var hog_shotFrame, hog_shotFile = func() (int, string) {
	n, file, ok := strings.Cut(os.Getenv("HOG_SCREENSHOT"), ":")
	if !ok {
		return 0, ""
	}
	i, _ := strconv.Atoi(n)
	return i, file
}()

var hog_presses = func() map[int][]string {
	m := map[int][]string{}
	for _, p := range strings.Split(os.Getenv("HOG_PRESS"), ",") {
		if n, key, ok := strings.Cut(p, ":"); ok {
			i, _ := strconv.Atoi(n)
			m[i] = append(m[i], key)
		}
	}
	return m
}()

// Whether HOG_PRESS presses the key at the update.
func hog_pressed(frame int, key string) bool {
	for _, k := range hog_presses[frame] {
		if k == key {
			return true
		}
	}
	return false
}

func hog_saveShot(screen *ebiten.Image) {
	b := screen.Bounds()
	img := image.NewRGBA(b)
	screen.ReadPixels(img.Pix)
	f, err := os.Create(hog_shotFile)
	if err != nil {
		panic(err.Error())
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		panic(err.Error())
	}
}

type hog_hold struct {
	from, to int
	key      string
}

var hog_holds = func() []hog_hold {
	var hs []hog_hold
	for _, p := range strings.Split(os.Getenv("HOG_HOLD"), ",") {
		span, key, ok := strings.Cut(p, ":")
		if !ok {
			continue
		}
		a, b, _ := strings.Cut(span, "-")
		from, _ := strconv.Atoi(a)
		to, _ := strconv.Atoi(b)
		hs = append(hs, hog_hold{from, to, key})
	}
	return hs
}()
