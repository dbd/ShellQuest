package ebit

import (
	"fmt"
	"image"
	"image/color"

	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/domain/resolve"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/game"
	"github.com/dbd/ShellQuest/internal/trace"
	eb "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type logLine struct {
	text string
	clr  color.Color
}

func buildLogLines(frame *client.Frame) []logLine {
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

func actorName(frame *client.Frame, id types.ActorID) string {
	if af, ok := frame.ActorMap[id]; ok {
		return af.Name
	}
	return "Unknown"
}

func renderLogs(dst *eb.Image, frame *client.Frame, paneRect image.Rectangle, face *text.GoTextFace, scale float64, scroll int) {
	if frame == nil {
		return
	}
	pad := int(8 * scale)
	lineH := int(20 * scale)
	x := paneRect.Min.X + pad
	baseY := paneRect.Min.Y + pad

	maxLines := (paneRect.Max.Y - paneRect.Min.Y - 2*pad) / lineH
	if maxLines < 1 {
		maxLines = 1
	}

	lines := buildLogLines(frame)

	start := len(lines) - maxLines - scroll
	if start < 0 {
		start = 0
	}
	end := start + maxLines
	if end > len(lines) {
		end = len(lines)
	}

	for i, l := range lines[start:end] {
		drawText(dst, l.text, x, baseY+i*lineH, face, l.clr)
	}
}
