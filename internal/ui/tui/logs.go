package tui

import (
	"fmt"
	"strings"

	"github.com/dbd/ShellQuest/internal/domain/resolve"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/game"
	"github.com/dbd/ShellQuest/internal/trace"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

func renderLogs(ctx RenderCtx, width, height int) string {
	var b strings.Builder
	c := cases.Title(language.English)
	maxLines := height - 2
	if maxLines < 1 {
		maxLines = 1
	}
	logs := ctx.frame.Log
	if len(logs) > maxLines {
		logs = logs[len(logs)-maxLines:]
	}
	for _, log := range logs {
		switch l := log.(type) {
		case *trace.EventRaw:
			if l.Level() != trace.Error {
				continue
			}
			s := ErrorMessageStyle.Render(fmt.Sprintf("%s!\n", c.String(l.String())))
			b.WriteString(s)
		case *game.RouteError:
			s := ErrorMessageStyle.Render(fmt.Sprintf("%s!\n", c.String(l.String())))
			b.WriteString(s)
		case *resolve.ReactedEvent:
			b.WriteString(l.Kind())
			b.WriteRune('\n')
		case *state.TurnStartedEvent:
			b.WriteString(l.String())
			b.WriteRune('\n')
		case *resolve.AttackEvent:
			b.WriteString(l.String())
			b.WriteRune('\n')
		case *resolve.AttackRollEvent:
			b.WriteString(l.String())
			b.WriteRune('\n')
		case *resolve.DamageEvent:
			b.WriteString(l.String())
			b.WriteRune('\n')
		}
	}
	ctx.logsView.SetContent(b.String())
	return LogsBorderStyle.Width(width).Height(height).Render(b.String())
}
