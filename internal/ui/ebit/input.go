package ebit

import (
	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/trace"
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
	var err error
	switch {
	case inpututil.IsKeyJustPressed(eb.KeyW) || inpututil.IsKeyJustPressed(eb.KeyArrowUp):
		err = cl.Move(client.Up)
	case inpututil.IsKeyJustPressed(eb.KeyS) || inpututil.IsKeyJustPressed(eb.KeyArrowDown):
		err = cl.Move(client.Down)
	case inpututil.IsKeyJustPressed(eb.KeyA) || inpututil.IsKeyJustPressed(eb.KeyArrowLeft):
		err = cl.Move(client.Left)
	case inpututil.IsKeyJustPressed(eb.KeyD) || inpututil.IsKeyJustPressed(eb.KeyArrowRight):
		err = cl.Move(client.Right)
	case inpututil.IsKeyJustPressed(eb.KeyPeriod):
		err = cl.EndTurn()
	}
	if err != nil {
		cl.Sink.Emit(&trace.EventRaw{Lvl: trace.Error, Name: err.Error()})
	}
	return nil
}
