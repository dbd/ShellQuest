package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

// reactClassPick holds a reaction spell, and the slot chosen for it, while the
// player picks which of several classes casts it.
type reactClassPick struct {
	option client.FeatureItem
	level  int
}

func handleReactionInput(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if m.reactClassPick != nil {
		return handleReactClassInput(m, key)
	}
	switch {
	case key == "enter" || isDigit(key):
		sel, ok := m.rctx.reactionsList.SelectedItem().(client.FeatureItem)
		if !ok {
			return m, nil
		}
		if !sel.Available() {
			m.frame.Log = append(m.frame.Log, trace.ErrorEvent(sel.Name+": "+sel.Unavailable, nil))
			return m, nil
		}
		level := 0
		if key != "enter" {
			level = int(key[0] - '0')
		}
		if sel.Spell != "" && level == 0 {
			m.frame.Log = append(m.frame.Log, trace.ErrorEvent(sel.Name+": press 1-9 to choose a slot level", nil))
			return m, nil
		}
		if sel.Spell == "" && level != 0 {
			return m, nil
		}
		if len(sel.Classes) > 1 {
			m.reactClassPick = &reactClassPick{option: sel, level: level}
			return m, nil
		}
		var ck types.ClassKey
		if len(sel.Classes) == 1 {
			ck = sel.Classes[0]
		}
		return sendReact(m, sel.ID, ck, level), nil
	case key == "q":
		return sendReact(m, types.InvalidFeatureInstanceID, "", 0), nil
	default:
		rl, cmd := m.rctx.reactionsList.Update(msg)
		m.rctx.reactionsList = &rl
		return m, cmd
	}
}

// handleReactClassInput picks the class, by its number in the list, that casts
// the pending reaction spell. q goes back to the reaction list.
func handleReactClassInput(m Model, key string) (tea.Model, tea.Cmd) {
	p := m.reactClassPick
	if key == "q" {
		m.reactClassPick = nil
		return m, nil
	}
	if !isDigit(key) {
		return m, nil
	}
	n := int(key[0] - '1')
	if n >= len(p.option.Classes) {
		return m, nil
	}
	m.reactClassPick = nil
	return sendReact(m, p.option.ID, p.option.Classes[n], p.level), nil
}

func sendReact(m Model, id types.FeatureInstanceID, ck types.ClassKey, level int) Model {
	m.sink.Emit(&trace.EventRaw{Name: "sending intent",
		Fields: map[string]any{"featureID": id, "classKey": ck, "slotLevel": level}})
	if err := m.cl.React(id, ck, level); err != nil {
		m.frame.Log = append(m.frame.Log, trace.ErrorEvent("Failed to react", err))
	}
	return m
}

func isDigit(key string) bool {
	return len(key) == 1 && key[0] >= '1' && key[0] <= '9'
}

func renderReactionsPicker(ctx RenderCtx, width, height int) string {
	var b strings.Builder
	b.WriteString("Select a reaction (spell: 1-9 for slot level)\n")
	b.WriteString(ctx.reactionsList.View())
	return PopupBorderStyle.Width(width).Height(height).Render(b.String())
}

func renderReactClassPicker(p *reactClassPick, width, height int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Cast %s as (q=back):\n", p.option.Name)
	for i, ck := range p.option.Classes {
		fmt.Fprintf(&b, "  [%d] %s\n", i+1, ck)
	}
	return PopupBorderStyle.Width(width).Height(height).Render(b.String())
}
