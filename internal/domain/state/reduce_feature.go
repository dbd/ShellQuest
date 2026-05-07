package state

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
)

func reduceGrantFeature(s *State, ev events.GrantFeature) []events.Event {
	// TODO: construct feature from registry using ev.Key, then call a.addFeature(f)
	// Feature registry does not exist yet.
	return nil
}

func reduceRemoveFeature(s *State, ev events.RemoveFeature) []events.Event {
	a := actorFor(s, ev.TargetID)
	if a == nil {
		return nil
	}
	a.removeFeature(ev.InstanceID)
	return nil
}

func reduceActivateFeature(s *State, ev events.ActivateFeature) []events.Event {
	a := actorFor(s, ev.TargetID)
	if a == nil {
		return nil
	}
	for _, f := range a.ActivatablesHooks() {
		if f.ID() == ev.InstanceID {
			f.Use(&hooks.UseCtx{Actor: a})
			break
		}
	}
	return nil
}
