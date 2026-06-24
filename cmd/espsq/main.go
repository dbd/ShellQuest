package main

import (
	"errors"
	"log"

	"github.com/dbd/ShellQuest/internal/ui/ebit"
	eb "github.com/hajimehoshi/ebiten/v2"
)

func main() {
	eb.SetWindowSize(ebit.ScreenWidth, ebit.ScreenHeight)
	eb.SetWindowTitle("espsq")
	g, err := ebit.NewGame()
	if err != nil {
		log.Fatal(err)
	}
	if err := eb.RunGame(g); err != nil && !errors.Is(err, eb.Termination) {
		log.Fatal(err)
	}
}
