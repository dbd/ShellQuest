package state

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/specs/class"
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
	grants := grantClassLevel(a, spec, cp.Level)
	evts := make([]events.Event, len(grants))
	for i, gf := range grants {
		evts[i] = gf
	}
	return evts
}

// grantClassLevel sets up the class's resource pools for the given level and
// returns the GrantFeature events for that level's features. Missing pools are
// created with Used = 0 and every pool's Uses is set to the level's capacity;
// Used on an existing pool is never reset, so leveling up does not replenish.
func grantClassLevel(a *Actor, spec class.ClassSpec, level int) []events.GrantFeature {
	if a.classes == nil {
		a.classes = make(map[types.ClassKey]types.ClassProgress)
	}
	cp := a.classes[spec.Key]
	if cp.Resources == nil {
		cp.Resources = make(map[types.ResourceKey]*types.Resource)
		a.classes[spec.Key] = cp
	}
	for _, rk := range spec.Resources {
		r, ok := cp.Resources[rk]
		if !ok {
			r = &types.Resource{}
			cp.Resources[rk] = r
		}
		r.Uses = rules.ResourceCapacity(rk, level)
	}

	var evts []events.GrantFeature
	for _, grant := range spec.Progression {
		if grant.Level == level {
			for _, key := range grant.GrantFeatures {
				evts = append(evts, events.GrantFeature{
					TargetID: a.ID(),
					Key:      key,
					ClassKey: spec.Key,
				})
			}
			break
		}
	}
	return evts
}
