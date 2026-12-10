package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/trace"
)

func handleFeatureSelectInput(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		if sel, ok := m.rctx.featureList.SelectedItem().(client.FeatureItem); ok {
			if !sel.Available() {
				m.frame.Log = append(m.frame.Log, trace.ErrorEvent(sel.Name+": "+sel.Unavailable, nil))
				return m, nil
			}
			err := m.cl.Activate(sel.ControllerOption)
			if err != nil {
				m.frame.Log = append(m.frame.Log, trace.ErrorEvent("failed to activate feature", err))
			}
		}
		return m, nil
	case "q":
		m.frame.FeatureSelectPending = false
		m.frame.FeatureOptions = nil
		return m, nil
	default:
		fl, cmd := m.rctx.featureList.Update(msg)
		m.rctx.featureList = &fl
		return m, cmd
	}
}

func renderFeaturePicker(ctx RenderCtx, width, height int) string {
	var b strings.Builder
	b.WriteString("Select a feature:\n")
	b.WriteString(ctx.featureList.View())
	return PopupBorderStyle.Width(width).Height(height).Render(b.String())
}
