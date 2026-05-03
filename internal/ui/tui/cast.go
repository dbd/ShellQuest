package tui

import (
	"fmt"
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
			sp := sel
			m.selectedSpell = &sp
			if sel.Spec.Level == 0 {
				m = proceedAfterSlotPick(m, 0)
			} else {
				m.slotPickPending = true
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
			err := m.cl.Cast(nil, m.cursorPos, m.selectedSpell.Key, m.selectedSlotLevel, m.selectedSpell.Spec.Cost, m.selectedSpell.ClassKey)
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

func handleSlotPickInput(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		m.slotPickPending = false
		m.selectedSpell = nil
	default:
		key := msg.String()
		if len(key) == 1 && key[0] >= '1' && key[0] <= '9' {
			level := int(key[0] - '0')
			slots := m.frame.CurrentActorFrame.SpellSlots
			if level >= m.selectedSpell.Spec.Level && slots[level] > 0 {
				m.slotPickPending = false
				m = proceedAfterSlotPick(m, level)
			}
		}
	}
	return m, nil
}

// proceedAfterSlotPick transitions to targeting or tile pick (area) or casts
// immediately (caster-origin area), using the chosen slot level.
func proceedAfterSlotPick(m Model, level int) Model {
	m.selectedSlotLevel = level
	sel := m.selectedSpell
	if sel.Spec.TargetingSpec.Mode == targeting.TargetArea {
		if sel.Spec.TargetingSpec.AreaSpec.CasterOrigin {
			pos, _ := m.cl.PlayerPos()
			err := m.cl.Cast(nil, pos, sel.Key, level, sel.Spec.Cost, sel.ClassKey)
			if err != nil {
				m.frame.Log = append(m.frame.Log, trace.ErrorEvent("failed to cast", err))
			}
			m.selectedSpell = nil
		} else {
			pos, _ := m.cl.PlayerPos()
			m.cursorPos = pos
			m.tilePickPending = true
		}
		return m
	}
	targets := m.cl.ValidTargets(sel.Spec.TargetingSpec)
	if len(targets) == 0 {
		m.frame.Log = append(m.frame.Log, trace.ErrorEvent("no valid targets", nil))
		m.selectedSpell = nil
		return m
	}
	m.selectedTargets = nil
	picksNeeded := sel.Spec.Scaling.TargetPerLevel[level]
	if picksNeeded == 0 {
		picksNeeded = 1
	}
	m.targetPicksLeft = picksNeeded
	m.rctx.TargetPicksLeft = picksNeeded
	m.frame.TargetingOptions = targets
	m.frame.TargetingPending = true
	return m
}

func renderSpellPicker(ctx RenderCtx, width, height int) string {
	var b strings.Builder
	b.WriteString("Select a spell:\n")
	b.WriteString(ctx.spellList.View())
	return PopupBorderStyle.Width(width).Height(height).Render(b.String())
}

func renderSlotPicker(spell *client.SpellItem, slots [10]int, width, height int) string {
	var b strings.Builder
	b.WriteString("Cast at slot level (q=cancel):\n")
	for lvl := spell.Spec.Level; lvl <= 9; lvl++ {
		if slots[lvl] > 0 {
			fmt.Fprintf(&b, "  [%d] %d remaining\n", lvl, slots[lvl])
		}
	}
	return PopupBorderStyle.Width(width).Height(height).Render(b.String())
}
