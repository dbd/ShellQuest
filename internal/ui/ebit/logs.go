package ebit

import (
	"fmt"
	"image/color"
	"math"

	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/domain/resolve"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/game"
	"github.com/dbd/ShellQuest/internal/trace"
)

type logLine struct {
	text string
	clr  color.Color
}

func buildLogLines(frame client.Frame) []logLine {
	var lines []logLine
	add := func(s string, clr color.Color) {
		lines = append(lines, logLine{s, clr})
	}

	for _, evt := range frame.Log {
		switch l := evt.(type) {
		case *trace.EventRaw:
			if l.Level() != trace.Error {
				continue
			}
			add(l.String()+"!", colorRed)
		case *game.RouteError:
			add(l.String()+"!", colorRed)
		case *resolve.ReactedEvent:
			add(l.Kind(), colorWhite)
		case *state.TurnStartedEvent:
			add(fmt.Sprintf("┫ %s turn started ┣", actorName(frame, l.Actor)), colorCyan)
		case *resolve.AttackEvent:
			add(l.String(), colorWhite)
		case *resolve.AttackRollEvent:
			if l.Success {
				add(l.String(), colorBrightGreen)
			} else {
				add(l.String(), colorRed)
			}
		case *game.ActorDiedEvent:
			add(l.String(), colorRed)
		case *resolve.DamageEvent:
			add(l.String(), colorRed)
		default:
			add(evt.String(), colorLightGrey)
		}
	}
	return lines
}

func actorName(frame client.Frame, id types.ActorID) string {
	if af, ok := frame.ActorMap[id]; ok {
		return af.Name
	}
	return "Unknown"
}

func renderLogs(ctx RenderCtx) {
	ctx.logImg.Clear()
	lw := ctx.logImg.Bounds().Dx()
	lh := ctx.logImg.Bounds().Dy()
	drawNineSlice(ctx.logImg, ctx.borders, bordersDef, 0, 0, lw, lh, ctx.scale)
	if !ctx.hasFrame {
		return
	}

	cs := int(math.Round(float64(bordersDef.TopLeft.H) * ctx.scale))
	pad := cs + int(math.Round(4*ctx.scale))
	lineH := int(20 * ctx.scale)
	x := pad
	baseY := pad

	h := ctx.logImg.Bounds().Dy()
	maxLines := (h - 2*pad) / lineH
	if maxLines < 1 {
		maxLines = 1
	}

	lines := buildLogLines(ctx.frame)

	start := len(lines) - maxLines - ctx.logScroll
	if start < 0 {
		start = 0
	}
	end := start + maxLines
	if end > len(lines) {
		end = len(lines)
	}

	for i, l := range lines[start:end] {
		drawText(ctx.logImg, l.text, x, baseY+i*lineH, ctx.face, l.clr)
	}
}
