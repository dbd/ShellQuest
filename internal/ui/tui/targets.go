package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

func handleTargetingInput(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		if sel, ok := m.rctx.targetList.SelectedItem().(client.TargetItem); ok {
			if m.selectedSpell != nil {
				m.selectedTargets = append(m.selectedTargets, sel.ID)
				m.targetPicksLeft--
				if m.targetPicksLeft > 0 {
					m.rctx.TargetPicksLeft = m.targetPicksLeft
					return m, nil
				}
				err := m.cl.Cast(m.selectedTargets, types.Pos{}, m.selectedSpell.Key, m.selectedSpell.Spec.Level, m.selectedSpell.Spec.Cost, m.selectedSpell.ClassKey)
				if err != nil {
					m.frame.Log = append(m.frame.Log, trace.ErrorEvent("failed to cast", err))
				}
				m.selectedSpell = nil
				m.selectedTargets = nil
				m.targetPicksLeft = 0
				m.rctx.TargetPicksLeft = 0
			} else {
				m.sink.Emit(&trace.EventRaw{Name: "sending attack intent",
					Fields: map[string]any{"target": sel.ID}})
				err := m.cl.Attack(sel.ID)
				if err != nil {
					m.frame.Log = append(m.frame.Log, trace.ErrorEvent("Failed to attack", err))
				}
			}
		}
		return m, nil
	case "q":
		m.frame.TargetingPending = false
		m.selectedSpell = nil
		m.selectedTargets = nil
		m.targetPicksLeft = 0
		m.rctx.TargetPicksLeft = 0
		return m, nil
	default:
		tl, cmd := m.rctx.targetList.Update(msg)
		m.rctx.targetList = &tl
		return m, cmd
	}
}

func renderTargetPicker(ctx RenderCtx, width, height int) string {
	var b strings.Builder
	if ctx.TargetPicksLeft > 1 {
		b.WriteString(fmt.Sprintf("Select a target (%d remaining):\n", ctx.TargetPicksLeft))
	} else {
		b.WriteString("Select a target:\n")
	}
	b.WriteString(ctx.targetList.View())
	return PopupBorderStyle.Width(width).Height(height).Render(b.String())
}
