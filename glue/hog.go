// Hög's side in Go: the game Ebitengine runs, which calls the callbacks a
// Hago program gives it, and what Hog.Graphics, Hog.Keyboard and Hog.Timer
// declare with foreign import go. The hog command copies this file next to
// the main.go hago makes, so it is part of the same package. Hago gives the
// callbacks as Go functions that run the actions they make.
package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type hog_game struct {
	width, height int
	update        func(float64)
	draw          func()
	keypressed    func(string)
	keyreleased   func(string)
	keys          []ebiten.Key
	frame         int
}

// What the callbacks draw on and with, set while they run: Ebitengine
// calls Update and Draw one after the other, never at once.
var (
	hog_screen     *ebiten.Image
	hog_color      = color.RGBA{255, 255, 255, 255}
	hog_background = color.RGBA{0, 0, 0, 255}
	hog_quitting   bool
	hog_start      = time.Now()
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
		g.keypressed(name)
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
	hog_screen = screen
	screen.Fill(hog_background)
	g.draw()
	hog_screen = nil
	if hog_shotFrame > 0 && g.frame >= hog_shotFrame {
		hog_saveShot(screen)
		hog_quitting = true
	}
}

func (g *hog_game) Layout(int, int) (int, int) { return g.width, g.height }

// love.run: load, then the window until the game quits or it is closed.
func hog_run(title string, width, height int, load func(), update func(float64), draw func(), keypressed func(string), keyreleased func(string)) {
	load()
	ebiten.SetWindowTitle(title)
	ebiten.SetWindowSize(width, height)
	g := &hog_game{width: width, height: height, update: update, draw: draw, keypressed: keypressed, keyreleased: keyreleased}
	if err := ebiten.RunGame(g); err != nil {
		panic(err.Error())
	}
}

func hog_quit() { hog_quitting = true }

// Hog.Graphics ------------------------------------------------------------------------

func hog_byte(c float64) uint8 { return uint8(math.Round(math.Max(0, math.Min(1, c)) * 255)) }

func hog_rgba(r, g, b, a float64) color.RGBA {
	// premultiplied, as Go's color.RGBA is
	return color.RGBA{hog_byte(r * a), hog_byte(g * a), hog_byte(b * a), hog_byte(a)}
}

func hog_setColor(r, g, b, a float64)           { hog_color = hog_rgba(r, g, b, a) }
func hog_setBackgroundColor(r, g, b, a float64) { hog_background = hog_rgba(r, g, b, a) }

func hog_rectangle(fill bool, x, y, w, h float64) {
	if hog_screen == nil {
		return
	}
	if fill {
		vector.FillRect(hog_screen, float32(x), float32(y), float32(w), float32(h), hog_color, true)
	} else {
		vector.StrokeRect(hog_screen, float32(x), float32(y), float32(w), float32(h), 1, hog_color, true)
	}
}

func hog_circle(fill bool, x, y, r float64) {
	if hog_screen == nil {
		return
	}
	if fill {
		vector.FillCircle(hog_screen, float32(x), float32(y), float32(r), hog_color, true)
	} else {
		vector.StrokeCircle(hog_screen, float32(x), float32(y), float32(r), 1, hog_color, true)
	}
}

func hog_line(x1, y1, x2, y2 float64) {
	if hog_screen == nil {
		return
	}
	vector.StrokeLine(hog_screen, float32(x1), float32(y1), float32(x2), float32(y2), 1, hog_color, true)
}

// Ebitengine's debug font, in white: enough for a score until Hög has fonts.
func hog_print(s string, x, y float64) {
	if hog_screen == nil {
		return
	}
	ebitenutil.DebugPrintAt(hog_screen, s, int(x), int(y))
}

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
// those updates, as if they had been pressed.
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
