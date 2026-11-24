package feature

import (
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// LevelUpAvailable is granted when an actor has enough XP to gain a level.
// The player activates it at will to choose a class and trigger ClassLevelGained.
type LevelUpAvailable struct {
	id   types.FeatureInstanceID
	used bool
}

var (
	_ hooks.Activatable = (*LevelUpAvailable)(nil)
	_ hooks.Dispel      = (*LevelUpAvailable)(nil)
)

func (f *LevelUpAvailable) ID() types.FeatureInstanceID { return f.id }
func (f *LevelUpAvailable) Type() types.FeatureKey      { return types.FeatureLevelUpAvailable }
func (f *LevelUpAvailable) Name() string                { return "Level Up Available" }

func (f *LevelUpAvailable) ToParams() types.Params {
	idSet := func(v any) {
		id := types.FeatureInstanceID(v.(uint64))
		if id == types.InvalidFeatureInstanceID {
			id = types.NewFeatureInstanceID()
		}
		f.id = id
	}
	return types.Params{
		"id": {
			Default: uint64(0),
			Hint:    types.HintID,
			Get:     func() any { return uint64(f.id) },
			Set:     idSet,
		},
		"used": {
			Default: false,
			Hint:    types.HintBool,
			Get:     func() any { return f.used },
			Set:     func(v any) { f.used = v.(bool) },
		},
	}
}

func (f *LevelUpAvailable) ActivationSpec(_ types.ActorIdentity) hooks.ActivationSpec {
	return hooks.ActivationSpec{
		Key:  f.id,
		Name: "Level Up",
		Cost: types.CostFree,
		Target: targeting.TargetSpec{
			Mode:        targeting.TargetSelf,
			RequiresLOS: false,
			Filter:      targeting.FilterSelf,
		},
		Description: "Gain a level in a class of your choice.",
		Tags:        types.Tags{},
	}
}

func (f *LevelUpAvailable) CanActivate(_ *hooks.ActivationCtx) error {
	return nil
}

func (f *LevelUpAvailable) Activate(ctx *hooks.ActivationCtx) (hooks.ActivationResult, error) {
	classes := registry.GlobalRegistry.Classes.All()
	options := make([]string, len(classes))
	for i, c := range classes {
		options[i] = c.Name
	}
	prompt := types.PromptCtx{
		Title:       "Level Up",
		Description: "Choose a class to gain a level in:",
		Options:     options,
	}
	ctx.Prompter.Prompt(&prompt)
	chosen := classes[prompt.Choice]
	return hooks.ActivationResult{
		Cost: types.CostFree,
		LevelUpIntents: []intent.IntentLevelUp{
			{ActorID: ctx.Actor.ID(), ClassKey: chosen.Key},
		},
		Dispel: true,
	}, nil
}

func (f *LevelUpAvailable) Use(_ *hooks.UseCtx) {
	f.used = true
}

// Dispel returns a non-zero result if the levelup was granted
func (f *LevelUpAvailable) Dispel(ctx *hooks.TurnCtx) hooks.DispelResult {
	if f.used {
		return hooks.DispelResult{
			FeatureInstanceID: f.id,
			Reason:            "Leveled up!",
		}
	}
	return hooks.DispelResult{}
}
