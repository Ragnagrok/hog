//go:build ignore

// Makes the images and the sound of examples/targets, so that they come
// from no one else's files: go run tools/targets-assets.go examples/targets
package main

import (
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

const size = 48

func main() {
	dir := os.Args[1]
	// two frames side by side: a target of red and white rings, and its burst
	img := image.NewRGBA(image.Rect(0, 0, 2*size, size))
	c := float64(size) / 2
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			d := math.Hypot(float64(x)+0.5-c, float64(y)+0.5-c)
			if d < c-1 {
				ring := int(d / (c / 4))
				if ring%2 == 0 {
					img.Set(x, y, color.RGBA{220, 40, 50, 255})
				} else {
					img.Set(x, y, color.RGBA{250, 245, 235, 255})
				}
			}
			a := math.Atan2(float64(y)+0.5-c, float64(x)+0.5-c)
			spike := c * (0.55 + 0.45*math.Abs(math.Cos(4*a)))
			if d < spike && d > c*0.3 {
				img.Set(size+x, y, color.RGBA{255, 200, 60, 255})
			}
		}
	}
	f, err := os.Create(filepath.Join(dir, "target.png"))
	check(err)
	check(png.Encode(f, img))
	check(f.Close())

	// a short pop: a falling tone that fades, 16-bit mono at 44100 Hz
	const rate = 44100
	n := rate / 8
	pcm := make([]int16, n)
	for i := range pcm {
		t := float64(i) / rate
		freq := 900 - 3000*t
		env := math.Exp(-t * 30)
		pcm[i] = int16(env * 12000 * math.Sin(2*math.Pi*freq*t))
	}
	w, err := os.Create(filepath.Join(dir, "pop.wav"))
	check(err)
	data := uint32(len(pcm) * 2)
	header := []any{
		[4]byte{'R', 'I', 'F', 'F'}, 36 + data, [4]byte{'W', 'A', 'V', 'E'},
		[4]byte{'f', 'm', 't', ' '}, uint32(16), uint16(1), uint16(1), uint32(rate), uint32(rate * 2), uint16(2), uint16(16),
		[4]byte{'d', 'a', 't', 'a'}, data,
	}
	for _, v := range header {
		check(binary.Write(w, binary.LittleEndian, v))
	}
	check(binary.Write(w, binary.LittleEndian, pcm))
	check(w.Close())
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}
