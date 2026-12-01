package rules

import (
	"fmt"
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// The eligibility checks are shared by the controllers, which list options,
// and the resolvers, which validate the one chosen, so the two can't disagree.
// They are side-effect-free: no spending, rolling, prompting or state change.
// Errors are player-facing reasons.

// Activator is an actor that can activate features on its turn.
type Activator interface {
	hooks.Activator
	HasAnyEffect(e []types.EffectType) bool
	IsDead() bool
}

// Reactor is a caster that can be offered reaction spells it has prepared.
type Reactor interface {
	Caster
	PreparedSpells() []types.SpellKey
}

// ReactionEligibility checks whether reactor can use reaction h for rctx's
// event. triggered is false when h's trigger doesn't match the event for this
// reactor, or when the spell the spec names isn't prepared; the reaction isn't
// relevant then and err is nil. Otherwise err is the first unmet requirement:
// the reaction budget, the slot for the spell, then the feature's own CanReact.
func ReactionEligibility(reactor Reactor, h hooks.Reaction, rctx *hooks.ReactionCtx) (triggered bool, err error) {
	spec := h.ReactionSpec()
	if !Triggered(spec.Trigger, rctx) {
		return false, nil
	}
	if spec.Spell != "" && !slices.Contains(reactor.PreparedSpells(), spec.Spell) {
		return false, nil
	}
	if err := PayError(reactor, types.CostReaction); err != nil {
		return true, err
	}
	if spec.Spell != "" {
		if err := slotError(reactor, spec.Spell); err != nil {
			return true, err
		}
	}
	return true, h.CanReact(rctx)
}

// ActivationEligibility checks whether actor can activate a now: the cost in
// its ActivationSpec, then the feature's own CanActivate.
func ActivationEligibility(actor Activator, a hooks.Activatable) error {
	if err := PayError(actor, a.ActivationSpec(actor).Cost); err != nil {
		return err
	}
	return a.CanActivate(hooks.NewActivationCtx(actor))
}

// slotError reports whether caster has a slot of the spell's level or higher.
func slotError(caster Caster, key types.SpellKey) error {
	spec, ok := registry.GlobalRegistry.Spells.Get(key)
	if !ok {
		return fmt.Errorf("unknown spell %s", key)
	}
	if spec.Level == 0 {
		return nil
	}
	slots := caster.SpellSlotsRemaining()
	for lvl := spec.Level; lvl < len(slots); lvl++ {
		if slots[lvl] > 0 {
			return nil
		}
	}
	return fmt.Errorf("no spell slot of level %d or higher", spec.Level)
}
