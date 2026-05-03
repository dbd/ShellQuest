package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/game"
	"github.com/dbd/ShellQuest/internal/trace"
)

func handleReactionInput(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		if sel, ok := m.rctx.reactionsList.SelectedItem().(game.ReactionOption); ok {
			m.sink.Emit(&trace.EventRaw{Name: "sending intent",
				Fields: map[string]any{"featureID": sel.FeatureInstanceID}})
			err := m.cl.React(sel.FeatureInstanceID)
			if err != nil {
				m.frame.Log = append(m.frame.Log, trace.ErrorEvent("Failed to react", err))
			}
		}
		return m, nil
	case "q":
		err := m.cl.React(types.InvalidFeatureInstanceID)
		if err != nil {
			m.frame.Log = append(m.frame.Log, trace.ErrorEvent("Failed to react", err))
		}
		return m, nil
	default:
		rl, cmd := m.rctx.reactionsList.Update(msg)
		m.rctx.reactionsList = &rl
		return m, cmd
	}
}

func renderReactionsPicker(ctx RenderCtx, width, height int) string {
	var b strings.Builder
	b.WriteString("Select a reaction\n")
	b.WriteString(ctx.reactionsList.View())
	return PopupBorderStyle.Width(width).Height(height).Render(b.String())
}
