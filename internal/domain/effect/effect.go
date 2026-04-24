package effect

import "github.com/dbd/ShellQuest/internal/domain/types"

func EffectTypesForEffect(t types.EffectType) ([]types.EffectType, bool) {
	switch t {
	case types.EffectHideousLaughter:
		return []types.EffectType{types.EffectProne, types.EffectIncapacitated}, true
	}
	return nil, false
}
