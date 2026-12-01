package feature

import (
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// SpellReaction offers prepared reaction spells through a single actor feature.
// The selected spell belongs to the reaction intent, never to persisted feature state.
type SpellReaction struct {
	id types.FeatureInstanceID
}

var _ hooks.Reaction = (*SpellReaction)(nil)

func NewSpellReaction(ctx Ctx) *SpellReaction {
	return &SpellReaction{id: ctx.InstanceID()}
}

func (f *SpellReaction) Type() types.FeatureKey      { return types.FeatureSpellReaction }
func (f *SpellReaction) ID() types.FeatureInstanceID { return f.id }
func (f *SpellReaction) Name() string                { return "Cast a Reaction Spell" }

func (f *SpellReaction) ReactionSpecs(ctx *hooks.ReactionCtx) []hooks.ReactionSpec {
	if ctx.Reactor == nil {
		return nil
	}
	keys := slices.Clone(ctx.Reactor.PreparedSpells())
	slices.Sort(keys)
	keys = slices.Compact(keys)
	var specs []hooks.ReactionSpec
	for _, key := range keys {
		spec, ok := registry.GlobalRegistry.Spells.Get(key)
		if !ok || spec.Cost != types.CostReaction || spec.ReactionTrigger == "" {
			continue
		}
		specs = append(specs, hooks.ReactionSpec{
			FeatureInstanceID: f.id, Name: spec.Name, Description: spec.Description,
			Trigger: spec.ReactionTrigger, Spell: key,
		})
	}
	return specs
}

// CanReact has no conditions beyond the preparation, trigger, reaction budget,
// and spell slot checked by ReactionEligibility.
func (f *SpellReaction) CanReact(*hooks.ReactionCtx) error { return nil }

// React casts the spell as the class and at the slot level the reactor chose.
// The reaction pays for it, so the cast has no cost. A self-targeted spell
// targets the reactor; any other targets the actor that triggered the reaction.
func (f *SpellReaction) React(ctx *hooks.ReactionCtx) (hooks.ReactionResult, error) {
	target := ctx.InitiatorActorID
	if spec, ok := registry.GlobalRegistry.Spells.Get(ctx.SpellKey); ok && spec.TargetingSpec.Mode == targeting.TargetSelf {
		target = ctx.ReactorActorID
	}
	return hooks.ReactionResult{
		Next: []intent.Intent{intent.IntentCast{
			CasterID:  ctx.ReactorActorID,
			TargetIDs: []types.ActorID{target},
			SpellKey:  ctx.SpellKey,
			ClassKey:  ctx.ClassKey,
			SlotLevel: ctx.SlotLevel,
		}},
	}, nil
}

func (f *SpellReaction) ToParams() types.Params {
	return types.Params{
		"id": {
			Default: uint64(f.id),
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
	}
}
