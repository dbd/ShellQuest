package feature

import (
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// SpellReaction casts a spell whose casting time is a reaction, such as Shield.
// Like Opportunity Attack, every actor has one per reaction spell; it is only
// offered to an actor with the spell prepared. Its trigger is the one the
// spell's spec declares.
type SpellReaction struct {
	id    types.FeatureInstanceID
	spell types.SpellKey
}

var _ hooks.Reaction = (*SpellReaction)(nil)

// NewSpellReaction creates the reaction for spell.
func NewSpellReaction(spell types.SpellKey) *SpellReaction {
	return &SpellReaction{id: types.NewFeatureInstanceID(), spell: spell}
}

func (f *SpellReaction) Type() types.FeatureKey      { return types.FeatureSpellReaction }
func (f *SpellReaction) ID() types.FeatureInstanceID { return f.id }
func (f *SpellReaction) Spell() types.SpellKey       { return f.spell }

func (f *SpellReaction) Name() string {
	if spec, ok := registry.GlobalRegistry.Spells.Get(f.spell); ok {
		return spec.Name
	}
	return string(f.spell)
}

// ReactionSpec carries the spell, so it is offered only when prepared and its
// slot is checked before it is offered.
func (f *SpellReaction) ReactionSpec() hooks.ReactionSpec {
	spec, _ := registry.GlobalRegistry.Spells.Get(f.spell)
	return hooks.ReactionSpec{
		FeatureInstanceID: f.id,
		Name:              f.Name(),
		Description:       spec.Description,
		Trigger:           spec.ReactionTrigger,
		Spell:             f.spell,
	}
}

// CanReact has no conditions beyond the trigger, the reaction and a slot.
func (f *SpellReaction) CanReact(*hooks.ReactionCtx) error { return nil }

// React casts the spell as the class and at the slot level the reactor chose.
// The reaction pays for it, so the cast has no cost. A self-targeted spell
// targets the reactor; any other targets the actor that triggered the reaction.
func (f *SpellReaction) React(ctx *hooks.ReactionCtx) (hooks.ReactionResult, error) {
	target := ctx.InitiatorActorID
	if spec, ok := registry.GlobalRegistry.Spells.Get(f.spell); ok && spec.TargetingSpec.Mode == targeting.TargetSelf {
		target = ctx.ReactorActorID
	}
	return hooks.ReactionResult{
		Next: []intent.Intent{intent.IntentCast{
			CasterID:  ctx.ReactorActorID,
			TargetIDs: []types.ActorID{target},
			SpellKey:  f.spell,
			ClassKey:  ctx.ClassKey,
			SlotLevel: ctx.SlotLevel,
		}},
	}, nil
}

func (f *SpellReaction) ToParams() types.Params {
	return types.Params{
		"id": {
			Default: uint64(0),
			Hint:    types.HintID,
			Get:     func() any { return uint64(f.id) },
			Set: func(v any) {
				id := types.FeatureInstanceID(v.(uint64))
				if id == types.InvalidFeatureInstanceID {
					id = types.NewFeatureInstanceID()
				}
				f.id = id
			},
		},
		"spell": {
			Default: string(f.spell),
			Hint:    types.HintString,
			Get:     func() any { return string(f.spell) },
			Set:     func(v any) { f.spell = types.SpellKey(v.(string)) },
		},
	}
}
