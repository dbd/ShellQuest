package feature

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

// RegisterAll registers base feature factories (non-class, non-effect features).
func RegisterAll(r *Registry) error {
	if err := r.RegisterFactory(types.FeatureOpportunityAttack, func(params map[string]any, ctx Ctx) (Feature, error) {
		f := &OpportunityAttack{}
		types.ApplyParams(f.ToParams(), params)
		return f, nil
	}); err != nil {
		return fmt.Errorf("failed to register OpportunityAttack factory: %w", err)
	}
	if err := r.RegisterFactory(types.FeatureDash, func(params map[string]any, ctx Ctx) (Feature, error) {
		f := &Dash{}
		types.ApplyParams(f.ToParams(), params)
		return f, nil
	}); err != nil {
		return fmt.Errorf("failed to register Dash factory: %w", err)
	}
	if err := r.RegisterFactory(types.FeatureSpellReaction, func(params map[string]any, ctx Ctx) (Feature, error) {
		f := NewSpellReaction(ctx)
		types.ApplyParams(f.ToParams(), params)
		return f, nil
	}); err != nil {
		return fmt.Errorf("failed to register SpellReaction factory: %w", err)
	}
	if err := r.RegisterFactory(types.FeatureLevelUpAvailable, func(params map[string]any, ctx Ctx) (Feature, error) {
		f := &LevelUpAvailable{id: types.NewFeatureInstanceID()}
		types.ApplyParams(f.ToParams(), params)
		return f, nil
	}); err != nil {
		return fmt.Errorf("failed to register LevelUpAvailable factory: %w", err)
	}
	return nil
}
