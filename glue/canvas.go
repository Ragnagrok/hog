package main

// Hog.Graphics: canvases and shaders.

import (
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// Canvases -----------------------------------------------------------------------------

func hog_newCanvas(w, h int) *hog_Image { return &hog_Image{ebiten.NewImage(w, h)} }

// What drawing goes to, kept while it goes to a canvas.
type hog_target struct {
	screen *ebiten.Image
	t      ebiten.GeoM
	stack  []ebiten.GeoM
	shader *hog_Shader
}

var hog_targets []hog_target

// Drawing goes to the canvas, with no transform nor shader, until
// hog_endCanvas; outside draw too, as in load.
func hog_beginCanvas(c *hog_Image) {
	hog_targets = append(hog_targets, hog_target{hog_screen, hog_t, hog_stack, hog_shader})
	hog_screen, hog_stack, hog_shader = c.img, nil, nil
	hog_t.Reset()
	// a quad's corner is not at 0, 0
	b := c.img.Bounds()
	hog_t.Translate(float64(b.Min.X), float64(b.Min.Y))
}

func hog_endCanvas() {
	n := len(hog_targets) - 1
	was := hog_targets[n]
	hog_targets = hog_targets[:n]
	hog_screen, hog_t, hog_stack, hog_shader = was.screen, was.t, was.stack, was.shader
}

func hog_clear(r, g, b, a float64) {
	if hog_screen != nil {
		hog_screen.Fill(hog_rgba(r, g, b, a))
	}
}

// Shaders ------------------------------------------------------------------------------

// A shader in Kage, Ebitengine's language, with what was sent to it.
type hog_Shader struct {
	shader   *ebiten.Shader
	uniforms map[string]any
	images   [4]*ebiten.Image
}

var hog_shader *hog_Shader

func hog_newShader(path string) *hog_Shader {
	b, err := hog_readAsset(path)
	if err != nil {
		panic("Hog.Graphics.newShader: " + err.Error())
	}
	return hog_compileShader("newShader: "+path, string(b))
}

func hog_newShaderFrom(source string) *hog_Shader { return hog_compileShader("newShaderFrom", source) }

func hog_compileShader(what, source string) *hog_Shader {
	if !strings.Contains(source, "//kage:unit pixels") {
		panic("Hog.Graphics." + what + ": a shader starts with the line //kage:unit pixels")
	}
	s, err := ebiten.NewShader([]byte(source))
	if err != nil {
		panic("Hog.Graphics." + what + ": " + err.Error())
	}
	return &hog_Shader{shader: s, uniforms: map[string]any{}}
}

func hog_setShader(s *hog_Shader) { hog_shader = s }
func hog_noShader()               { hog_shader = nil }

func hog_send(s *hog_Shader, name string, values List[float64]) {
	var xs []float32
	for c := values; c != nil; c = c.F1.force() {
		xs = append(xs, float32(c.F0))
	}
	s.uniforms[name] = xs
}

func hog_sendImage(s *hog_Shader, n int, i *hog_Image) {
	if n < 1 || n > 3 {
		panic("Hog.Graphics.sendImage: the images sent are 1, 2 and 3 (0 is the one drawn)")
	}
	s.images[n] = i.img
}

func hog_shade(w, h int, first *ebiten.Image, place ebiten.GeoM) {
	op := &ebiten.DrawRectShaderOptions{GeoM: place, ColorScale: hog_scale(), Uniforms: hog_shader.uniforms, Images: hog_shader.images}
	op.Images[0] = first
	for _, i := range op.Images {
		if i != nil && (i.Bounds().Dx() != w || i.Bounds().Dy() != h) {
			panic("Hog.Graphics: the images sent to a shader must be as big as what is drawn with it")
		}
		if i != nil && i == hog_screen {
			panic("Hog.Graphics: a canvas cannot be drawn on itself")
		}
	}
	hog_screen.DrawRectShader(w, h, hog_shader.shader, op)
}

func hog_shadeImage(i *hog_Image, place ebiten.GeoM) {
	hog_shade(i.img.Bounds().Dx(), i.img.Bounds().Dy(), i.img, place)
}

// A filled rectangle: one of whole pixels, scaled to its size.
func hog_shadeRectangle(x, y, w, h float64) {
	iw, ih := int(math.Ceil(w)), int(math.Ceil(h))
	if iw <= 0 || ih <= 0 {
		return
	}
	var place ebiten.GeoM
	place.Scale(w/float64(iw), h/float64(ih))
	place.Translate(x, y)
	place.Concat(hog_t)
	hog_shade(iw, ih, nil, place)
}
