package tui

import (
	"fmt"
	"strings"

	"github.com/dbd/ShellQuest/internal/domain/resolve"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/game"
	"github.com/dbd/ShellQuest/internal/trace"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

var actorIDName map[types.ActorID]string

func renderLogs(ctx RenderCtx, width, height int) string {
	if actorIDName == nil {
		actorIDName = make(map[types.ActorID]string)
	}
	var b strings.Builder
	c := cases.Title(language.English)
	maxLines := height - 1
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
			cf, ok := ctx.frame.ActorMap[l.Actor]
			name := "Unknown"
			if ok {
				name = cf.Name
			}
			b.WriteString(TurnHeaderStyle.Render(fmt.Sprintf(" ┫ %s turn started ┣", name)))
			b.WriteRune('\n')
		case *resolve.AttackEvent:
			cf, ok := ctx.frame.ActorMap[l.Attacker]
			attacker := "Unknown"
			if ok {
				attacker = cf.Name
			}
			cf, ok = ctx.frame.ActorMap[l.Defender]
			defender := "Unknown"
			if ok {
				defender = cf.Name
			}
			fmt.Fprintf(&b, "   %s attacked %s", attacker, defender)
			b.WriteRune('\n')
		case *resolve.AttackRollEvent:
			b.WriteString("   ")
			if l.Success {
				b.WriteString(SuccessStyle.Render(l.String()))
			} else {
				b.WriteString(ErrorMessageStyle.Render(l.String()))
			}
			b.WriteRune('\n')
		case *game.ActorDiedEvent:
			b.WriteString(ErrorMessageStyle.Render(fmt.Sprintf("%s has died!", l.ActorName)))
			b.WriteRune('\n')
		case *resolve.DamageEvent:
			cf, ok := ctx.frame.ActorMap[l.Target]
			name := "Unknown"
			if ok {
				name = cf.Name
			}
			var parts []string
			for i, roll := range l.Rolled {
				if i < len(l.Dice) {
					parts = append(parts, fmt.Sprintf("%d(d%d)", roll, int(l.Dice[i])))
				} else {
					parts = append(parts, fmt.Sprintf("%d", roll))
				}
			}
			if l.Base != 0 {
				parts = append(parts, fmt.Sprintf("%d", l.Base))
			}
			var dmgStr string
			if len(parts) == 0 {
				dmgStr = fmt.Sprintf("%d", l.Taken)
			} else {
				dmgStr = fmt.Sprintf("%s -> %d", strings.Join(parts, " + "), l.Taken)
			}
			fmt.Fprintf(&b, "   %s took %s damage", name, DamageNumStyle.Render(dmgStr))
			b.WriteRune('\n')
		}
	}
	ctx.logsView.SetContent(b.String())
	return LogsBorderStyle.Width(width).Height(height).Render(b.String())
}
