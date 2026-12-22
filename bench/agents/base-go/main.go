package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

type game struct{}

func (g *game) Update() error { return nil }

func (g *game) Draw(screen *ebiten.Image) { ebitenutil.DebugPrint(screen, title()) }

func (g *game) Layout(int, int) (int, int) { return 800, 600 }

func main() {
	ebiten.SetWindowSize(800, 600)
	ebiten.SetWindowTitle(title())
	if err := ebiten.RunGame(&game{}); err != nil {
		log.Fatal(err)
	}
}
