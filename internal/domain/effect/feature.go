package effect

import "github.com/dbd/ShellQuest/internal/domain/types"

// FeatureTypeKeyForEffect maps effect types to behavior feature types
// This is the authoritative mapping between lifecycle (Effect) and behavior (Feature)
func FeatureTypeKeyForEffect(t types.EffectType) (types.FeatureKey, bool) {
	switch t {
	case types.EffectRaging:
		return types.FeatureRaging, true
	case types.EffectRecklessAttacking:
		return types.FeatureRecklessAttacking, true
	case types.EffectConcentrating:
		return types.FeatureConcentrating, true
	case types.EffectShielded:
		return types.FeatureShielded, true
	}
	return types.FeatureUnknown, false
}
