package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/dbd/ShellQuest/internal/trace"
)

func handleRerollInput(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y":
		err := m.cl.Reroll(true)
		if err != nil {
			m.frame.Log = append(m.frame.Log, trace.ErrorEvent("Failed to reroll", err))
		}
	case "n":
		err := m.cl.Reroll(true)
		if err != nil {
			m.frame.Log = append(m.frame.Log, trace.ErrorEvent("Failed to reroll", err))
		}
	}
	return m, nil
}

func renderRerollPrompt(ctx RenderCtx, width, height int) string {
	var b strings.Builder
	b.WriteString("Reroll?\n")
	b.WriteString("Trigger: " + ctx.frame.RerollTrigger + "\n")
	b.WriteString("y or n")
	return PopupBorderStyle.Width(width).Height(height).Render(b.String())
}
