package state

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
)

func reduceGrantFeature(s *State, ev events.GrantFeature) []events.Event {
	a := actorFor(s, ev.TargetID)
	if a == nil {
		return nil
	}
	f, err := s.Features.NewWithParams(ev.Key, ev.Params, feature.Ctx{OwnerID: ev.TargetID, ClassKey: ev.ClassKey})
	if err != nil {
		return nil
	}
	a.addFeature(f)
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
	for _, f := range hooks.Of[hooks.Activatable](a.Hooks()) {
		if f.ID() == ev.InstanceID {
			f.Use(&hooks.UseCtx{Actor: a})
			break
		}
	}
	return nil
}
