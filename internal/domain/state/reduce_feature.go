package state

import "github.com/dbd/ShellQuest/internal/domain/events"

func reduceFeatureGranted(s *State, ev events.FeatureGranted) {
	// TODO: construct feature from registry using ev.Key, then call a.addFeature(f)
	// Feature registry does not exist yet.
}

func reduceFeatureRemoved(s *State, ev events.FeatureRemoved) {
	a := actorFor(s, ev.TargetID)
	if a == nil {
		return
	}
	a.removeFeature(ev.InstanceID)
}
