package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/trace"
)

// reactSpellPick holds a reaction spell while the player picks its slot
// level. The option already names the class that casts it.
type reactSpellPick struct {
	option     client.FeatureItem
	spellLevel int
}

func handleReactionInput(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if m.reactSpellPick != nil {
		return handleReactSlotInput(m, key)
	}
	switch key {
	case "enter":
		sel, ok := m.rctx.reactionsList.SelectedItem().(client.FeatureItem)
		if !ok {
			return m, nil
		}
		if !sel.Available() {
			m.frame.Log = append(m.frame.Log, trace.ErrorEvent(sel.Name+": "+sel.Unavailable, nil))
			return m, nil
		}
		if sel.Spell == "" {
			return sendReact(m, sel, 0), nil
		}
		spellLevel := 0
		if spec, ok := m.frame.Registry.Spells.Get(sel.Spell); ok {
			spellLevel = spec.Level
		}
		if spellLevel == 0 {
			return sendReact(m, sel, 0), nil
		}
		m.reactSpellPick = &reactSpellPick{option: sel, spellLevel: spellLevel}
		return m, nil
	case "q":
		m.sink.Emit(&trace.EventRaw{Name: "declining reaction"})
		if err := m.cl.Decline(); err != nil {
			m.frame.Log = append(m.frame.Log, trace.ErrorEvent("Failed to decline", err))
		}
		return m, nil
	default:
		rl, cmd := m.rctx.reactionsList.Update(msg)
		m.rctx.reactionsList = &rl
		return m, cmd
	}
}

// reactorSlots is the reacting actor's remaining spell slots.
func (m Model) reactorSlots() [10]int {
	return m.frame.ActorMap[m.frame.ReactionActorID].SpellSlots
}

// handleReactSlotInput picks the slot level for the pending reaction spell
// and casts it. q goes back to the reaction list.
func handleReactSlotInput(m Model, key string) (tea.Model, tea.Cmd) {
	if key == "q" {
		m.reactSpellPick = nil
		return m, nil
	}
	if !isDigit(key) {
		return m, nil
	}
	level := int(key[0] - '0')
	if level < m.reactSpellPick.spellLevel || m.reactorSlots()[level] < 1 {
		return m, nil
	}
	opt := m.reactSpellPick.option
	m.reactSpellPick = nil
	return sendReact(m, opt, level), nil
}

func sendReact(m Model, opt client.FeatureItem, level int) Model {
	m.sink.Emit(&trace.EventRaw{Name: "sending reaction",
		Fields: map[string]any{"option": opt.ControllerOption, "slotLevel": level}})
	if err := m.cl.React(opt.ControllerOption, level); err != nil {
		m.frame.Log = append(m.frame.Log, trace.ErrorEvent("Failed to react", err))
	}
	return m
}

func isDigit(key string) bool {
	return len(key) == 1 && key[0] >= '1' && key[0] <= '9'
}

func renderReactionsPicker(ctx RenderCtx, width, height int) string {
	var b strings.Builder
	b.WriteString("Select a reaction\n")
	b.WriteString(ctx.reactionsList.View())
	return PopupBorderStyle.Width(width).Height(height).Render(b.String())
}

func renderReactSpellPicker(p *reactSpellPick, slots [10]int, width, height int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Cast %s at slot level (q=back):\n", p.option.Title())
	for lvl := max(p.spellLevel, 1); lvl <= 9; lvl++ {
		if slots[lvl] > 0 {
			fmt.Fprintf(&b, "  [%d] %d remaining\n", lvl, slots[lvl])
		}
	}
	return PopupBorderStyle.Width(width).Height(height).Render(b.String())
}
