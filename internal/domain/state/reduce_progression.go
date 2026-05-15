package state

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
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
	return nil
}
