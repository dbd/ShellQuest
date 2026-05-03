package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

func handleSpellSelectInput(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		if sel, ok := m.rctx.spellList.SelectedItem().(client.SpellItem); ok {
			m.frame.SpellSelectPending = false
			m.frame.SpellOptions = nil
			switch sel.Spec.TargetingSpec.Mode {
			case targeting.TargetArea:
				if sel.Spec.TargetingSpec.AreaSpec.CasterOrigin {
					pos, _ := m.cl.PlayerPos()
					err := m.cl.Cast(nil, pos, sel.Key, sel.Spec.Level, sel.Spec.Cost, sel.ClassKey)
					if err != nil {
						m.frame.Log = append(m.frame.Log, trace.ErrorEvent("failed to cast", err))
					}
				} else {
					sp := sel
					m.selectedSpell = &sp
					pos, _ := m.cl.PlayerPos()
					m.cursorPos = pos
					m.tilePickPending = true
				}
			default:
				targets := m.cl.ValidTargets(sel.Spec.TargetingSpec)
				if len(targets) == 0 {
					m.frame.Log = append(m.frame.Log, trace.ErrorEvent("no valid targets", nil))
					return m, nil
				}
				sp := sel
				m.selectedSpell = &sp
				m.selectedTargets = nil
				picksNeeded := sel.Spec.Scaling.TargetPerLevel[sel.Spec.Level]
				if picksNeeded == 0 {
					picksNeeded = 1
				}
				m.targetPicksLeft = picksNeeded
				m.rctx.TargetPicksLeft = picksNeeded
				m.frame.TargetingOptions = targets
				m.frame.TargetingPending = true
			}
		}
		return m, nil
	case "q":
		m.frame.SpellSelectPending = false
		return m, nil
	default:
		sl, cmd := m.rctx.spellList.Update(msg)
		m.rctx.spellList = &sl
		return m, cmd
	}
}

func handleTilePickInput(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "w":
		m.moveCursor(types.Pos{X: m.cursorPos.X, Y: m.cursorPos.Y - 1})
	case "s":
		m.moveCursor(types.Pos{X: m.cursorPos.X, Y: m.cursorPos.Y + 1})
	case "a":
		m.moveCursor(types.Pos{X: m.cursorPos.X - 1, Y: m.cursorPos.Y})
	case "d":
		m.moveCursor(types.Pos{X: m.cursorPos.X + 1, Y: m.cursorPos.Y})
	case "enter":
		if m.selectedSpell != nil {
			err := m.cl.Cast(nil, m.cursorPos, m.selectedSpell.Key, m.selectedSpell.Spec.Level, m.selectedSpell.Spec.Cost, m.selectedSpell.ClassKey)
			if err != nil {
				m.frame.Log = append(m.frame.Log, trace.ErrorEvent("failed to cast", err))
			}
			m.selectedSpell = nil
		}
		m.tilePickPending = false
	case "q":
		m.selectedSpell = nil
		m.tilePickPending = false
	}
	return m, nil
}

func renderSpellPicker(ctx RenderCtx, width, height int) string {
	var b strings.Builder
	b.WriteString("Select a spell:\n")
	b.WriteString(ctx.spellList.View())
	return PopupBorderStyle.Width(width).Height(height).Render(b.String())
}
