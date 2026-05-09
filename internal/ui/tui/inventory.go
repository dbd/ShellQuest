package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/trace"
)

func handleInventoryInput(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		if m.frame.NeedsInput {
			if sel, ok := m.rctx.inventoryList.SelectedItem().(client.InventoryItem); ok {
				var err error
				if sel.Equipped {
					err = m.cl.Unequip(sel.ID)
				} else {
					err = m.cl.Equip(sel.ID)
				}
				if err != nil {
					m.frame.Log = append(m.frame.Log, trace.ErrorEvent("failed to equip item", err))
				}
			}
			m.inventoryPending = false
		}
		return m, nil
	case "q":
		m.inventoryPending = false
		return m, nil
	default:
		il, cmd := m.rctx.inventoryList.Update(msg)
		m.rctx.inventoryList = &il
		return m, cmd
	}
}

func renderInventoryPicker(ctx RenderCtx, width, height int) string {
	var b strings.Builder
	b.WriteString("Inventory (Enter to equip/unequip, q to close)\n")
	b.WriteString(ctx.inventoryList.View())
	return PopupBorderStyle.Width(width).Height(height).Render(b.String())
}
