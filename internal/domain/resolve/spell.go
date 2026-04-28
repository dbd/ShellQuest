package resolve

import (
	"fmt"
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func ResolveCastIntent(ctx Ctx, i intent.IntentCast) ([]events.Event, error) {
	evts := []events.Event{}

	// PHASE 1: Validation

	// 1. lookup
	caster, ok := ctx.CasterLookup(i.CasterID)
	if !ok {
		return nil, fmt.Errorf("failed to lookup turn ender: %d", i.CasterID)
	}

	// 2. Start a span for all the log messages
	span, end := ctx.Sink.BeginSpan(NewCastEvent(caster.ID(), i.SpellKey))
	ctx.Sink = span
	defer end(nil)

	// 3: Check cost
	cost := i.Cost
	if cost <= 0 {
		// Default to action until there is evidence that there
		// are free attacks
		cost = types.CostAction
	}

	// 4: Check the economy
	switch {
	case cost == types.CostAction && !rules.HasAction(caster):
		return evts, fmt.Errorf("out of actions")
	case cost == types.CostBonusAction && !rules.HasBonusAct(caster):
		return evts, fmt.Errorf("out of bonus actions")
	case cost == types.CostReaction && !rules.HasReaction(caster):
		return evts, fmt.Errorf("out of reactions")
	}

	// 5: Check if the spell is known by the class
	sClasses, ok := caster.SpellClass(i.SpellKey)
	if !ok || !slices.ContainsFunc(sClasses, func(c types.ClassKey) bool {
		return c == i.ClassKey
	}) {
		return evts, fmt.Errorf("%s is not known by %s", i.SpellKey, i.ClassKey)
	}

	// 6. Check if the spell is prepared
	if !slices.ContainsFunc(caster.PreparedSpells(), func(c types.SpellKey) bool {
		return c == i.SpellKey
	}) {
		return evts, fmt.Errorf("%s is not prepared", i.SpellKey)
	}

	// 7. Check if the specs exists
	spec, ok := registry.GlobalRegistry.Spells.Get(i.SpellKey)
	if !ok {
		return evts, fmt.Errorf("%s is not registered", i.SpellKey)
	}
	class, ok := registry.GlobalRegistry.Classes.Get(i.ClassKey)
	if !ok {
		return evts, fmt.Errorf("%s is not registered", i.ClassKey)
	}

	// 8. check if we have the slot
	if i.SlotLevel > 0 && caster.SpellSlotsRemaining()[i.SlotLevel] < 1 {
		return evts, fmt.Errorf("not enough spell slots to cast %d", i.SlotLevel)
	}

	if spec.Scaling.TargetPerLevel[i.SlotLevel] > 0 && spec.Scaling.TargetPerLevel[i.SlotLevel] != len(i.TargetIDs) {
		return evts, fmt.Errorf("target count does not match spell level target count")
	}

	if spec.TargetingSpec.UniqueTargets {
		for j, tid := range i.TargetIDs {
			if slices.ContainsFunc(i.TargetIDs[j+1:], func(stid types.ActorID) bool {
				return stid == tid
			}) {
				return evts, fmt.Errorf("must contain unique target ids")
			}
		}
	}

	// PHASE 2: Base events
	evts = append(evts,
		events.TurnBudgetSpent{ActorID: i.CasterID, Cost: cost},
		events.SpellCast{ActorID: i.CasterID, SpellKey: i.SpellKey, SlotLevel: i.SlotLevel},
		events.SpellSlotUsed{ActorID: i.CasterID, SpellKey: i.SpellKey, SlotLevel: i.SlotLevel},
	)

	return evts, nil
}
