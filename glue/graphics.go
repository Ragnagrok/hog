package main

// Hog.Graphics: what draw draws with, as love.graphics.

import (
	"bytes"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/goregular"
)

// The screen while draw runs, and what it draws with: the colour, the
// font, and the transform, a matrix kept on a stack by push and pop.
var (
	hog_screen     *ebiten.Image
	hog_color      = color.RGBA{255, 255, 255, 255}
	hog_background = color.RGBA{0, 0, 0, 255}
	hog_font       *hog_Font
	hog_t          ebiten.GeoM
	hog_stack      []ebiten.GeoM
)

func hog_at(x, y float64) (float32, float32) {
	px, py := hog_t.Apply(x, y)
	return float32(px), float32(py)
}

// How much the transform scales lengths (for a circle's radius and a
// line's width), and whether it turns or skews (a rectangle is then a
// polygon).
func hog_lengthScale() float64 {
	return math.Sqrt(math.Abs(hog_t.Element(0, 0)*hog_t.Element(1, 1) - hog_t.Element(0, 1)*hog_t.Element(1, 0)))
}

func hog_turned() bool { return hog_t.Element(0, 1) != 0 || hog_t.Element(1, 0) != 0 }

func hog_beginFrame(screen *ebiten.Image) {
	hog_screen = screen
	hog_t.Reset()
	hog_stack = hog_stack[:0]
	hog_shader = nil
	screen.Fill(hog_background)
}

func hog_byte(c float64) uint8 { return uint8(math.Round(math.Max(0, math.Min(1, c)) * 255)) }

func hog_rgba(r, g, b, a float64) color.RGBA {
	// premultiplied, as Go's color.RGBA is
	return color.RGBA{hog_byte(r * a), hog_byte(g * a), hog_byte(b * a), hog_byte(a)}
}

func hog_setColor(r, g, b, a float64)           { hog_color = hog_rgba(r, g, b, a) }
func hog_setBackgroundColor(r, g, b, a float64) { hog_background = hog_rgba(r, g, b, a) }

// Shapes -------------------------------------------------------------------------------

func hog_rectangle(fill bool, x, y, w, h float64) {
	if hog_screen == nil {
		return
	}
	if fill && hog_shader != nil {
		hog_shadeRectangle(x, y, w, h)
		return
	}
	if hog_turned() {
		hog_path(fill, []float64{x, y, x + w, y, x + w, y + h, x, y + h})
		return
	}
	x0, y0 := hog_at(x, y)
	x1, y1 := hog_at(x+w, y+h)
	if fill {
		vector.FillRect(hog_screen, x0, y0, x1-x0, y1-y0, hog_color, true)
	} else {
		vector.StrokeRect(hog_screen, x0, y0, x1-x0, y1-y0, 1, hog_color, true)
	}
}

func hog_circle(fill bool, x, y, r float64) {
	if hog_screen == nil {
		return
	}
	cx, cy := hog_at(x, y)
	sr := float32(r * hog_lengthScale())
	if fill {
		vector.FillCircle(hog_screen, cx, cy, sr, hog_color, true)
	} else {
		vector.StrokeCircle(hog_screen, cx, cy, sr, 1, hog_color, true)
	}
}

func hog_line(x1, y1, x2, y2 float64) {
	if hog_screen == nil {
		return
	}
	ax, ay := hog_at(x1, y1)
	bx, by := hog_at(x2, y2)
	vector.StrokeLine(hog_screen, ax, ay, bx, by, 1, hog_color, true)
}

// A polygon through the points x1, y1, x2, y2, ...
func hog_polygon(fill bool, coords List[float64]) {
	if hog_screen == nil {
		return
	}
	var xs []float64
	for c := coords; c != nil; c = c.F1.force() {
		xs = append(xs, c.F0)
	}
	hog_path(fill, xs)
}

func hog_path(fill bool, xs []float64) {
	var path vector.Path
	for i := 0; i+1 < len(xs); i += 2 {
		px, py := hog_at(xs[i], xs[i+1])
		if i == 0 {
			path.MoveTo(px, py)
		} else {
			path.LineTo(px, py)
		}
	}
	path.Close()
	if fill {
		vector.FillPath(hog_screen, &path, &vector.FillOptions{}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: hog_scale()})
	} else {
		vector.StrokePath(hog_screen, &path, &vector.StrokeOptions{Width: 1}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: hog_scale()})
	}
}

func hog_scale() ebiten.ColorScale {
	var s ebiten.ColorScale
	s.ScaleWithColor(hog_color)
	return s
}

// Transforms ---------------------------------------------------------------------------

func hog_push() { hog_stack = append(hog_stack, hog_t) }

func hog_pop() {
	if n := len(hog_stack); n > 0 {
		hog_t, hog_stack = hog_stack[n-1], hog_stack[:n-1]
	}
}

// Each applies to what follows in the coordinates set before, as LÖVE's:
// the new step first, then the transform there was.
func hog_then(step ebiten.GeoM) {
	step.Concat(hog_t)
	hog_t = step
}

func hog_translate(dx, dy float64) {
	var g ebiten.GeoM
	g.Translate(dx, dy)
	hog_then(g)
}

func hog_scaleBy(sx, sy float64) {
	var g ebiten.GeoM
	g.Scale(sx, sy)
	hog_then(g)
}

func hog_rotate(r float64) {
	var g ebiten.GeoM
	g.Rotate(r)
	hog_then(g)
}

func hog_origin() { hog_t.Reset() }

// Images -------------------------------------------------------------------------------

// An image, or a part of one (a quad), drawn as it is or tinted by the
// colour set.
type hog_Image struct{ img *ebiten.Image }

func hog_newImage(path string) *hog_Image {
	b, err := hog_readAsset(path)
	if err != nil {
		panic("Hog.Graphics.newImage: " + err.Error())
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		panic("Hog.Graphics.newImage: " + path + ": " + err.Error())
	}
	return &hog_Image{ebiten.NewImageFromImage(img)}
}

func hog_imageWidth(i *hog_Image) int  { return i.img.Bounds().Dx() }
func hog_imageHeight(i *hog_Image) int { return i.img.Bounds().Dy() }

func hog_newQuad(i *hog_Image, x, y, w, h int) *hog_Image {
	b := i.img.Bounds()
	r := image.Rect(b.Min.X+x, b.Min.Y+y, b.Min.X+x+w, b.Min.Y+y+h).Intersect(b)
	return &hog_Image{i.img.SubImage(r).(*ebiten.Image)}
}

// Drawn at x, y, turned by r radians around its origin ox, oy (in its own
// pixels), scaled by sx, sy, as love.graphics.draw.
func hog_draw(i *hog_Image, x, y, r, sx, sy, ox, oy float64) {
	if hog_screen == nil {
		return
	}
	if i.img == hog_screen {
		panic("Hog.Graphics.draw: a canvas cannot be drawn on itself")
	}
	var place ebiten.GeoM
	place.Translate(-ox, -oy)
	place.Scale(sx, sy)
	place.Rotate(r)
	place.Translate(x, y)
	place.Concat(hog_t)
	if hog_shader != nil {
		hog_shadeImage(i, place)
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM = place
	op.ColorScale = hog_scale()
	op.Filter = ebiten.FilterNearest
	hog_screen.DrawImage(i.img, op)
}

// Text ---------------------------------------------------------------------------------

type hog_Font struct{ face *text.GoTextFace }

var hog_goRegular = func() *text.GoTextFaceSource {
	s, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		panic(err.Error())
	}
	return s
}()

func hog_defaultFont(size float64) *hog_Font {
	return &hog_Font{&text.GoTextFace{Source: hog_goRegular, Size: size}}
}

func hog_newFont(path string, size float64) *hog_Font {
	b, err := hog_readAsset(path)
	if err != nil {
		panic("Hog.Graphics.newFont: " + err.Error())
	}
	s, err := text.NewGoTextFaceSource(bytes.NewReader(b))
	if err != nil {
		panic("Hog.Graphics.newFont: " + path + ": " + err.Error())
	}
	return &hog_Font{&text.GoTextFace{Source: s, Size: size}}
}

func hog_setFont(f *hog_Font) { hog_font = f }

func hog_currentFont() *hog_Font {
	if hog_font == nil {
		hog_font = hog_defaultFont(14)
	}
	return hog_font
}

func hog_textWidth(f *hog_Font, s string) float64 {
	w, _ := text.Measure(s, f.face, f.face.Size*1.25)
	return w
}

func hog_textHeight(f *hog_Font) float64 { return f.face.Size * 1.25 }

// Text at x, y in the font and colour set, its lines broken at "\n" and,
// if width is more than 0, between words so that none is wider; each line
// put left (align 0), centred (1) or right (2) within the width, as LÖVE's
// printf.
func hog_printf(s string, x, y, width float64, align int) {
	if hog_screen == nil {
		return
	}
	f := hog_currentFont()
	for i, line := range hog_wrap(f, s, width) {
		lx := x
		switch align {
		case 1:
			lx += (width - hog_textWidth(f, line)) / 2
		case 2:
			lx += width - hog_textWidth(f, line)
		}
		op := &text.DrawOptions{}
		op.GeoM.Translate(lx, y+float64(i)*hog_textHeight(f))
		op.GeoM.Concat(hog_t)
		op.ColorScale = hog_scale()
		text.Draw(hog_screen, line, f.face, op)
	}
}

func hog_print(s string, x, y float64) { hog_printf(s, x, y, 0, 0) }

// The lines of s: its own, each broken between words where it would be
// wider than width (a word wider than width alone stays whole).
func hog_wrap(f *hog_Font, s string, width float64) []string {
	var lines []string
	for _, para := range strings.Split(s, "\n") {
		// a line that fits stays as it is, its spaces too
		if width <= 0 || hog_textWidth(f, para) <= width {
			lines = append(lines, para)
			continue
		}
		line := ""
		for _, word := range strings.Fields(para) {
			if line != "" && hog_textWidth(f, line+" "+word) > width {
				lines = append(lines, line)
				line = word
			} else if line == "" {
				line = word
			} else {
				line += " " + word
			}
		}
		lines = append(lines, line)
	}
	return lines
}

// How many lines printf makes of s in a width, for placing what follows.
func hog_lineCount(f *hog_Font, s string, width float64) int { return len(hog_wrap(f, s, width)) }
