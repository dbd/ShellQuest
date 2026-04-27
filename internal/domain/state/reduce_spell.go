package state

import "github.com/dbd/ShellQuest/internal/domain/events"

func reduceSpellSlotUsed(s *State, ev events.SpellSlotUsed) []events.Event {
	a := actorFor(s, ev.ActorID)
	if a == nil {
		return nil
	}
	a.spellSlotState.SlotsCurrent[ev.SlotLevel]--
	return nil
}
