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
	}
	return types.FeatureUnknown, false
}

func EffectTypesForEffect(t types.EffectType) ([]types.EffectType, bool) {
	switch t {
	case types.EffectHideousLaughter:
		return []types.EffectType{types.EffectProne, types.EffectIncapacitated}, true
	}
	return nil, false
}
