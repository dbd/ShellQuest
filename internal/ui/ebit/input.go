package ebit

import (
	"github.com/dbd/ShellQuest/internal/client"
	eb "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

func handleInput(cl *client.Client, frame *client.Frame) error {
	if inpututil.IsKeyJustPressed(eb.KeyEscape) || inpututil.IsKeyJustPressed(eb.KeyQ) {
		return eb.Termination
	}
	if frame == nil || !frame.NeedsInput {
		return nil
	}
	switch {
	case inpututil.IsKeyJustPressed(eb.KeyW) || inpututil.IsKeyJustPressed(eb.KeyArrowUp):
		cl.Move(client.Up)
	case inpututil.IsKeyJustPressed(eb.KeyS) || inpututil.IsKeyJustPressed(eb.KeyArrowDown):
		cl.Move(client.Down)
	case inpututil.IsKeyJustPressed(eb.KeyA) || inpututil.IsKeyJustPressed(eb.KeyArrowLeft):
		cl.Move(client.Left)
	case inpututil.IsKeyJustPressed(eb.KeyD) || inpututil.IsKeyJustPressed(eb.KeyArrowRight):
		cl.Move(client.Right)
	case inpututil.IsKeyJustPressed(eb.KeyPeriod):
		cl.EndTurn()
	}
	return nil
}
