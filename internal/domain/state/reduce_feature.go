package state

import "github.com/dbd/ShellQuest/internal/domain/events"

func reduceGrantFeature(s *State, ev events.GrantFeature) {
	// TODO: construct feature from registry using ev.Key, then call a.addFeature(f)
	// Feature registry does not exist yet.
}

func reduceRemoveFeature(s *State, ev events.RemoveFeature) {
	a := actorFor(s, ev.TargetID)
	if a == nil {
		return
	}
	a.removeFeature(ev.InstanceID)
}

func reduceActivateFeature(s *State, ev events.ActivateFeature) {
	a := actorFor(s, ev.TargetID)
	if a == nil {
		return
	}
	features := a.Features()
	for _, f := range features.Activatables {
		if f.ID() == ev.InstanceID {
			f.Use()
			break
		}
	}
}
