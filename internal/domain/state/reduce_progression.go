package state

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func reduceXpGained(s *State, ev events.XpGained) []events.Event {
	a := actorFor(s, ev.ActorID)
	if a == nil {
		return nil
	}
	before := rules.LevelForXP(a.xp)
	a.xp += ev.Amount
	after := rules.LevelForXP(a.xp)
	gained := after - before
	if gained <= 0 {
		return nil
	}
	evts := make([]events.Event, gained)
	for i := range gained {
		evts[i] = events.GrantFeature{
			TargetID: ev.ActorID,
			Key:      types.FeatureLevelUpAvailable,
		}
	}
	return evts
}

func reduceClassLevelGained(s *State, ev events.ClassLevelGained) []events.Event {
	a := actorFor(s, ev.ActorID)
	if a == nil {
		return nil
	}
	if a.classes == nil {
		a.classes = make(map[types.ClassKey]types.ClassProgress)
	}
	cp := a.classes[ev.ClassKey]
	cp.Class = ev.ClassKey
	cp.Level++
	if cp.Resources == nil {
		cp.Resources = make(map[types.ResourceKey]*types.Resource)
	}
	a.classes[ev.ClassKey] = cp
	a.maxHp += ev.HPGain

	spec, ok := registry.GlobalRegistry.Classes.Get(ev.ClassKey)
	if !ok {
		return nil
	}
	var evts []events.Event
	for _, grant := range spec.Progression {
		if grant.Level == cp.Level {
			for _, key := range grant.GrantFeatures {
				evts = append(evts, events.GrantFeature{
					TargetID: ev.ActorID,
					Key:      key,
					ClassKey: ev.ClassKey,
				})
			}
			break
		}
	}
	return evts
}
