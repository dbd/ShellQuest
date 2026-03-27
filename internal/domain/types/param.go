package types

import "github.com/dbd/ShellQuest/internal/utils"

type ParamHint int

const (
	HintString ParamHint = iota
	HintInt
	HintID
	HintBool
	HintStats
	HintAllegiance
	HintClassMap
	HintSpellSlotState
	HintTurnBudget
	HintFeatureSlice
	HintEffectSlice
	HintInventory
	HintEquipment
	HintItemTemplate
	HintTags
)

type Param struct {
	Default any
	Hint    ParamHint
	Get     func() any
	Set     func(any)
}

type Params map[string]Param

type Saveable interface {
	ToParams() Params
}

func ApplyParams(schema Params, params map[string]any) {
	for key, param := range schema {
		switch param.Hint {
		case HintString:
			if params == nil {
				param.Set(param.Default.(string))
				continue
			}
			if v, err := utils.String(params, key, param.Default.(string)); err == nil {
				param.Set(v)
			}
		case HintID:
			if params == nil {
				param.Set(param.Default.(uint64))
				continue
			}
			if v, err := utils.UInt64(params, key, param.Default.(uint64)); err == nil {
				param.Set(v)
			}
		case HintBool:
			if params == nil {
				param.Set(param.Default.(bool))
				continue
			}
			if v, err := utils.Bool(params, key, param.Default.(bool)); err == nil {
				param.Set(v)
			}
		case HintInt:
			if params == nil {
				param.Set(param.Default)
				continue
			}
			if v, err := utils.Int(params, key, param.Default.(int)); err == nil {
				param.Set(v)
			}
		case HintTags:
			if params == nil {
				param.Set(param.Default.(Tags))
				continue
			}
			if v, err := utils.StringSlice(params, key, param.Default.([]string)); err == nil {
				tags := Tags{}
				for _, ts := range v {
					if t := TagFromString(ts); t != nil {
						tags.Add(t)
					}
				}
				param.Set(tags)
			}
		}
	}

}
