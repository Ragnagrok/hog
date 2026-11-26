//go:build ignore

// Makes the sounds of examples/asteroids, so that they come from no one
// else's files: go run tools/asteroids-assets.go examples/asteroids
package main

import (
	"encoding/binary"
	"math"
	"math/rand"
	"os"
	"path/filepath"
)

const rate = 44100

func main() {
	dir := os.Args[1]
	r := rand.New(rand.NewSource(1))
	// a shot: a short falling blip
	write(filepath.Join(dir, "shoot.wav"), 0.12, func(t float64) float64 {
		return math.Exp(-t*25) * 0.5 * square(2*math.Pi*(1400-6000*t)*t)
	})
	// an explosion: noise that dies away, low-passed so that it rumbles
	last := 0.0
	write(filepath.Join(dir, "bang.wav"), 0.6, func(t float64) float64 {
		last += (r.Float64()*2 - 1 - last) * 0.15
		return math.Exp(-t*6) * 2.2 * last
	})
	// the engine: a low rumble that loops without a click (it starts and
	// ends at the same level)
	prev := 0.0
	write(filepath.Join(dir, "thrust.wav"), 0.5, func(t float64) float64 {
		prev += (r.Float64()*2 - 1 - prev) * 0.05
		fade := math.Min(1, math.Min(t, 0.5-t)*40)
		return 1.5 * prev * fade
	})
}

func square(phase float64) float64 {
	if math.Sin(phase) >= 0 {
		return 1
	}
	return -1
}

// 16-bit mono WAV of f over seconds.
func write(path string, seconds float64, f func(t float64) float64) {
	n := int(seconds * rate)
	pcm := make([]int16, n)
	for i := range pcm {
		v := f(float64(i) / rate)
		pcm[i] = int16(math.Max(-1, math.Min(1, v)) * 12000)
	}
	w, err := os.Create(path)
	check(err)
	data := uint32(len(pcm) * 2)
	for _, v := range []any{
		[4]byte{'R', 'I', 'F', 'F'}, 36 + data, [4]byte{'W', 'A', 'V', 'E'},
		[4]byte{'f', 'm', 't', ' '}, uint32(16), uint16(1), uint16(1), uint32(rate), uint32(rate * 2), uint16(2), uint16(16),
		[4]byte{'d', 'a', 't', 'a'}, data,
	} {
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
