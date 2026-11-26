package main

// Hog.Graphics: what draw draws with, as love.graphics.

import (
	"bytes"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"math"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/goregular"
)

// The screen while draw runs, and what it draws with: the colour, the
// font, and the transform (a translation and a scale, kept on a stack by
// push and pop).
var (
	hog_screen     *ebiten.Image
	hog_color      = color.RGBA{255, 255, 255, 255}
	hog_background = color.RGBA{0, 0, 0, 255}
	hog_font       *hog_Font
	hog_t          = hog_transform{sx: 1, sy: 1}
	hog_stack      []hog_transform
)

type hog_transform struct{ tx, ty, sx, sy float64 }

func (t hog_transform) at(x, y float64) (float32, float32) {
	return float32(x*t.sx + t.tx), float32(y*t.sy + t.ty)
}

func hog_beginFrame(screen *ebiten.Image) {
	hog_screen = screen
	hog_t = hog_transform{sx: 1, sy: 1}
	hog_stack = hog_stack[:0]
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
	x0, y0 := hog_t.at(x, y)
	sw, sh := float32(w*hog_t.sx), float32(h*hog_t.sy)
	if fill {
		vector.FillRect(hog_screen, x0, y0, sw, sh, hog_color, true)
	} else {
		vector.StrokeRect(hog_screen, x0, y0, sw, sh, 1, hog_color, true)
	}
}

func hog_circle(fill bool, x, y, r float64) {
	if hog_screen == nil {
		return
	}
	cx, cy := hog_t.at(x, y)
	sr := float32(r * hog_t.sx)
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
	ax, ay := hog_t.at(x1, y1)
	bx, by := hog_t.at(x2, y2)
	vector.StrokeLine(hog_screen, ax, ay, bx, by, 1, hog_color, true)
}

// A polygon through the points x1, y1, x2, y2, ...
func hog_polygon(fill bool, coords List[float64]) {
	if hog_screen == nil {
		return
	}
	var path vector.Path
	first := true
	for c := coords; c != nil; {
		next := c.F1.force()
		if next == nil {
			break
		}
		px, py := hog_t.at(c.F0, next.F0)
		if first {
			path.MoveTo(px, py)
			first = false
		} else {
			path.LineTo(px, py)
		}
		c = next.F1.force()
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

func hog_translate(dx, dy float64) {
	hog_t.tx += dx * hog_t.sx
	hog_t.ty += dy * hog_t.sy
}

func hog_scaleBy(sx, sy float64) {
	hog_t.sx *= sx
	hog_t.sy *= sy
}

func hog_origin() { hog_t = hog_transform{sx: 1, sy: 1} }

// Images -------------------------------------------------------------------------------

// An image, or a part of one (a quad), drawn as it is or tinted by the
// colour set.
type hog_Image struct{ img *ebiten.Image }

func hog_newImage(path string) *hog_Image {
	f, err := os.Open(path)
	if err != nil {
		panic("Hog.Graphics.newImage: " + err.Error())
	}
	defer f.Close()
	img, err := png.Decode(f)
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
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-ox, -oy)
	op.GeoM.Scale(sx, sy)
	op.GeoM.Rotate(r)
	op.GeoM.Translate(x, y)
	op.GeoM.Scale(hog_t.sx, hog_t.sy)
	op.GeoM.Translate(hog_t.tx, hog_t.ty)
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
	b, err := os.ReadFile(path)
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

// Text at x, y in the font and colour set; align is 0 left, 1 centred, 2
// right, within a width that starts at x.
func hog_printf(s string, x, y, width float64, align int) {
	if hog_screen == nil {
		return
	}
	f := hog_currentFont()
	switch align {
	case 1:
		x += (width - hog_textWidth(f, s)) / 2
	case 2:
		x += width - hog_textWidth(f, s)
	}
	op := &text.DrawOptions{}
	op.LineSpacing = hog_textHeight(f)
	op.GeoM.Translate(x, y)
	op.GeoM.Scale(hog_t.sx, hog_t.sy)
	op.GeoM.Translate(hog_t.tx, hog_t.ty)
	op.ColorScale = hog_scale()
	text.Draw(hog_screen, s, f.face, op)
}

func hog_print(s string, x, y float64) { hog_printf(s, x, y, 0, 0) }
