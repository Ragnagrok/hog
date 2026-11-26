// Hög's side in Go: the game Ebitengine runs, which calls the callbacks a
// Hago program gives it, and what Hog.Graphics, Hog.Keyboard and Hog.Timer
// declare with foreign import go. The hog command copies this file next to
// the main.go hago makes, so it is part of the same package. Hago gives the
// callbacks as Go functions that run the actions they make.
package main

import (
	"image"
	"image/png"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type hog_game struct {
	width, height int
	update        func(float64)
	draw          func()
	keypressed    func(string)
	keyreleased   func(string)
	mousepressed  func(float64, float64, int)
	mousereleased func(float64, float64, int)
	keys          []ebiten.Key
	frame         int
}

// What the callbacks draw on and with, set while they run: Ebitengine
// calls Update and Draw one after the other, never at once.
var (
	hog_quitting bool
	hog_start    = time.Now()
)

func (g *hog_game) Update() error {
	if hog_quitting {
		return ebiten.Termination
	}
	g.frame++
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
	g.keys = inpututil.AppendJustReleasedKeys(g.keys[:0])
	for _, k := range g.keys {
		g.keyreleased(hog_keyName(k))
	}
	// a fixed step: Update runs TPS times a second
	g.update(1 / float64(ebiten.TPS()))
	if hog_quitting {
		return ebiten.Termination
	}
	return nil
}

func (g *hog_game) Draw(screen *ebiten.Image) {
	hog_beginFrame(screen)
	g.draw()
	hog_screen = nil
	if hog_shotFrame > 0 && g.frame >= hog_shotFrame {
		hog_saveShot(screen)
		hog_quitting = true
	}
}

func (g *hog_game) Layout(int, int) (int, int) { return g.width, g.height }

// love.run: load, then the window until the game quits or it is closed.
func hog_run(title string, width, height int, load func(), update func(float64), draw func(), keypressed func(string), keyreleased func(string), mousepressed func(float64, float64, int), mousereleased func(float64, float64, int)) {
	load()
	ebiten.SetWindowTitle(title)
	ebiten.SetWindowSize(width, height)
	g := &hog_game{width: width, height: height, update: update, draw: draw, keypressed: keypressed, keyreleased: keyreleased, mousepressed: mousepressed, mousereleased: mousereleased}
	if err := ebiten.RunGame(g); err != nil {
		panic(err.Error())
	}
}

func hog_quit() { hog_quitting = true }

// Hog.Keyboard -------------------------------------------------------------------------

func hog_isDown(name string) bool {
	k, ok := hog_keys[name]
	return ok && ebiten.IsKeyPressed(k)
}

// Hog.Timer ----------------------------------------------------------------------------

func hog_getFPS() int       { return int(math.Round(ebiten.ActualFPS())) }
func hog_getTime() float64  { return time.Since(hog_start).Seconds() }
func hog_getDelta() float64 { return 1 / float64(ebiten.TPS()) }

// For tests: HOG_SCREENSHOT=N:FILE saves what is drawn at update N as a
// PNG and quits; HOG_PRESS=N:KEY,M:KEY gives keypressed those keys at
// those updates, as if they had been pressed; N:click@XxY clicks the left
// button at X, Y.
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
