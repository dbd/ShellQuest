package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

// reactSpellPick holds a reaction spell while the player picks its slot level,
// then, when several classes have it prepared, the class that casts it.
type reactSpellPick struct {
	option     client.FeatureItem
	spellLevel int
	level      int
	slotPicked bool
}

func handleReactionInput(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if p := m.reactSpellPick; p != nil {
		if !p.slotPicked {
			return handleReactSlotInput(m, key)
		}
		return handleReactClassInput(m, key)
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
			return sendReact(m, sel.ID, "", "", 0), nil
		}
		spellLevel := 0
		if spec, ok := m.frame.Registry.Spells.Get(sel.Spell); ok {
			spellLevel = spec.Level
		}
		m.reactSpellPick = &reactSpellPick{option: sel, spellLevel: spellLevel}
		if spellLevel == 0 {
			return pickReactSlot(m, 0), nil
		}
		return m, nil
	case "q":
		return sendReact(m, types.InvalidFeatureInstanceID, "", "", 0), nil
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

// handleReactSlotInput picks the slot level for the pending reaction spell.
// q goes back to the reaction list.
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
	return pickReactSlot(m, level), nil
}

// pickReactSlot records the slot, then casts, or asks for the class when
// several classes have the spell prepared.
func pickReactSlot(m Model, level int) Model {
	p := *m.reactSpellPick
	p.level = level
	p.slotPicked = true
	if len(p.option.Classes) > 1 {
		m.reactSpellPick = &p
		return m
	}
	m.reactSpellPick = nil
	var ck types.ClassKey
	if len(p.option.Classes) == 1 {
		ck = p.option.Classes[0]
	}
	return sendReact(m, p.option.ID, p.option.Spell, ck, level)
}

// handleReactClassInput picks, by its number in the list, the class that casts
// the pending reaction spell. q goes back to the slot picker.
func handleReactClassInput(m Model, key string) (tea.Model, tea.Cmd) {
	p := m.reactSpellPick
	if key == "q" {
		back := *p
		back.slotPicked = false
		m.reactSpellPick = &back
		if back.spellLevel == 0 {
			m.reactSpellPick = nil
		}
		return m, nil
	}
	if !isDigit(key) {
		return m, nil
	}
	n := int(key[0] - '1')
	if n >= len(p.option.Classes) {
		return m, nil
	}
	m.reactSpellPick = nil
	return sendReact(m, p.option.ID, p.option.Spell, p.option.Classes[n], p.level), nil
}

func sendReact(m Model, id types.FeatureInstanceID, spell types.SpellKey, ck types.ClassKey, level int) Model {
	m.sink.Emit(&trace.EventRaw{Name: "sending intent",
		Fields: map[string]any{"featureID": id, "spellKey": spell, "classKey": ck, "slotLevel": level}})
	if err := m.cl.React(id, spell, ck, level); err != nil {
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
	if !p.slotPicked {
		fmt.Fprintf(&b, "Cast %s at slot level (q=back):\n", p.option.Name)
		for lvl := max(p.spellLevel, 1); lvl <= 9; lvl++ {
			if slots[lvl] > 0 {
				fmt.Fprintf(&b, "  [%d] %d remaining\n", lvl, slots[lvl])
			}
		}
	} else {
		fmt.Fprintf(&b, "Cast %s as (q=back):\n", p.option.Name)
		for i, ck := range p.option.Classes {
			fmt.Fprintf(&b, "  [%d] %s\n", i+1, ck)
		}
	}
	return PopupBorderStyle.Width(width).Height(height).Render(b.String())
}
