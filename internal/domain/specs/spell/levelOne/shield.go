package levelOne

import (
	"github.com/dbd/ShellQuest/internal/domain/specs/spell"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// Shield is cast as a reaction to being hit by an attack. Its effect lasts
// until the start of the caster's next turn; the Shielded feature ends it.
func Shield() spell.SpellSpec {
	return spell.SpellSpec{
		Level:           1,
		Key:             types.SpellShield,
		Name:            "Shield",
		Description:     "When you are hit by an attack, gain +5 AC until the start of your next turn, including against the triggering attack.",
		Cost:            types.CostReaction,
		Effect:          types.EffectShielded,
		Duration:        types.DurationIndefinite,
		CastTime:        types.DurationInstaneous,
		School:          types.SpellSchoolAbjuration,
		Tags:            types.Tags{},
		ReactionTrigger: types.TriggerHitByAttack,
		TargetingSpec: targeting.TargetSpec{
			Mode:        targeting.TargetSelf,
			Filter:      targeting.FilterSelf,
			LOEExempt:   true,
			RequiresLOS: false,
		},
	}
}
