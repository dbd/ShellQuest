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
	"github.com/dbd/ShellQuest/internal/ui/ebit/components"
	"github.com/dbd/ShellQuest/internal/ui/ebit/sprite"
	"github.com/ebitenui/ebitenui/widget"
)

const maxLogLines = 30

type logPanel struct {
	labels []*widget.Label
	scroll int
}

// newLogPanel builds the bordered log panel and pre-allocates maxLogLines
// hidden labels stacked vertically inside it; updateLogPanel fills in the
// visible window each frame.
func newLogPanel(ctx RenderCtx) (*widget.Container, logPanel) {
	cs := int(math.Round(float64(sprite.DefaultBorder.TopLeft.H) * ctx.scale))
	pad := cs + int(math.Round(4*ctx.scale))

	root := components.NewPanel(ctx.panelNS, widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(widget.DirectionVertical),
		widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(pad)),
		widget.RowLayoutOpts.Spacing(0),
	))

	list, labels := components.NewLabelStack(ctx.face, maxLogLines)
	root.AddChild(list)

	return root, logPanel{labels: labels}
}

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
			add(fmt.Sprintf("┫ %s turn started ┣", actorName(frame, l.Actor)), colorBackground)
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

// updateLogPanel fills the visible window of ctx.logPanel's pre-allocated
// labels with the most recent log lines (accounting for scroll), hiding the
// rest.
func updateLogPanel(ctx RenderCtx) {
	lp := &ctx.logPanel
	lines := buildLogLines(ctx.frame)
	maxLines := len(lp.labels)

	start := len(lines) - maxLines - lp.scroll
	if start < 0 {
		start = 0
	}
	end := start + maxLines
	if end > len(lines) {
		end = len(lines)
	}
	visible := lines[start:end]

	for i, l := range lp.labels {
		if i >= len(visible) {
			components.SetLabelVisible(l, false)
			continue
		}
		l.Label = visible[i].text
		components.SetLabelColor(l, visible[i].clr)
		components.SetLabelVisible(l, true)
	}
}
