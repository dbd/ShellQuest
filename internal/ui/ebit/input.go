package ebit

import (
	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/trace"
	eb "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const chordFrames = 6 // ~100ms at 60fps

func (g *Game) handleInput(frame client.Frame) error {
	if g.tilePickPending {
		return g.handleTilePickInput()
	}
	if g.slotPickPending {
		return g.handleSlotPickInput()
	}
	if g.rctx.frame.TargetingPending {
		return g.handleTargetingInput()
	}
	if g.rctx.frame.SpellSelectPending {
		return g.handleSpellSelectInput()
	}
	if inpututil.IsKeyJustPressed(eb.KeyEscape) || inpututil.IsKeyJustPressed(eb.KeyQ) {
		return eb.Termination
	}
	if !frame.NeedsInput {
		g.pendingMove = false
		return nil
	}

	shift := eb.IsKeyPressed(eb.KeyShiftLeft) || eb.IsKeyPressed(eb.KeyShiftRight)
	if shift && inpututil.IsKeyJustPressed(eb.KeyA) {
		g.openAttackPicker()
		g.rctx.frame.TargetingPending = true
		return nil
	}
	if shift && inpututil.IsKeyJustPressed(eb.KeyC) {
		g.openSpellPicker()
		g.rctx.frame.SpellSelectPending = true
		return nil
	}

	var dx, dy int
	if inpututil.IsKeyJustPressed(eb.KeyW) || inpututil.IsKeyJustPressed(eb.KeyArrowUp) {
		dy = -1
	}
	if inpututil.IsKeyJustPressed(eb.KeyS) || inpututil.IsKeyJustPressed(eb.KeyArrowDown) {
		dy = 1
	}
	if inpututil.IsKeyJustPressed(eb.KeyA) || inpututil.IsKeyJustPressed(eb.KeyArrowLeft) {
		dx = -1
	}
	if inpututil.IsKeyJustPressed(eb.KeyD) || inpututil.IsKeyJustPressed(eb.KeyArrowRight) {
		dx = 1
	}

	if dx != 0 || dy != 0 {
		if g.pendingMove {
			g.pendingMove = false
			g.move(g.pendingDX+dx, g.pendingDY+dy)
		} else if dx != 0 && dy != 0 {
			g.move(dx, dy)
		} else {
			g.pendingMove = true
			g.pendingDX, g.pendingDY = dx, dy
			g.pendingMoveTicks = chordFrames
		}
	}

	if g.pendingMove {
		g.pendingMoveTicks--
		if g.pendingMoveTicks <= 0 {
			g.pendingMove = false
			g.move(g.pendingDX, g.pendingDY)
		}
	}

	if inpututil.IsKeyJustPressed(eb.KeyPeriod) {
		if err := g.cl.EndTurn(); err != nil {
			g.sink.Emit(&trace.EventRaw{Lvl: trace.Error, Name: err.Error()})
		}
	}
	return nil
}

func (g *Game) move(dx, dy int) {
	if err := g.cl.MoveXY(dx, dy); err != nil {
		g.sink.Emit(&trace.EventRaw{Lvl: trace.Error, Name: err.Error()})
	}
}
