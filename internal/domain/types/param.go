package types

import "github.com/dbd/ShellQuest/internal/utils"

type ParamHint int

const (
	HintString ParamHint = iota
	HintInt
	HintID
	HintIDs
	HintBool
	HintStats
	HintGroups
	HintClassMap
	HintSpellSlotState
	HintTurnBudget
	HintFeatureSlice
	HintEffectSlice
	HintInventory
	HintEquipment
	HintItemTemplate
	HintTags
	HintFloat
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

// FlattenParams calls Get() on each param and returns a plain map.
func FlattenParams(p Params) map[string]any {
	m := make(map[string]any, len(p))
	for k, param := range p {
		m[k] = param.Get()
	}
	return m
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
		case HintInt:
			if params == nil {
				param.Set(param.Default)
				continue
			}
			if v, err := utils.Int(params, key, param.Default.(int)); err == nil {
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
		case HintIDs:
			if params == nil {
				param.Set(param.Default.([]uint64))
				continue
			}
			if v, err := utils.Uint64Slice(params, key, param.Default.([]uint64)); err == nil {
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
		case HintStats:
			def := param.Default.(Stats)
			if params == nil {
				param.Set(def)
				continue
			}
			v, ok := params[key]
			if !ok || v == nil {
				param.Set(def)
				continue
			}
			s, ok := v.(Stats)
			if !ok {
				param.Set(def)
				continue
			}
			param.Set(s)
		case HintClassMap:
			def := param.Default.(map[ClassKey]ClassProgress)
			if params == nil {
				param.Set(def)
				continue
			}
			v, ok := params[key]
			if !ok || v == nil {
				param.Set(def)
				continue
			}
			s, ok := v.(map[ClassKey]ClassProgress)
			if !ok {
				param.Set(def)
				continue
			}
			param.Set(s)
		case HintSpellSlotState:
			def := param.Default.(SpellSlotState)
			if params == nil {
				param.Set(def)
				continue
			}
			v, ok := params[key]
			if !ok || v == nil {
				param.Set(def)
				continue
			}
			s, ok := v.(SpellSlotState)
			if !ok {
				param.Set(def)
				continue
			}
			param.Set(s)
		case HintTurnBudget:
			def := param.Default.(TurnBudget)
			if params == nil {
				param.Set(def)
				continue
			}
			v, ok := params[key]
			if !ok || v == nil {
				param.Set(def)
				continue
			}
			s, ok := v.(TurnBudget)
			if !ok {
				param.Set(def)
				continue
			}
			param.Set(s)
		case HintTags:
			if params == nil {
				param.Set(param.Default.(Tags))
				continue
			}
			if v, err := utils.StringSlice(params, key, []string{}); err == nil {
				tags := Tags{}
				for _, ts := range v {
					if t := TagFromString(ts); t != nil {
						tags.Add(t)
					}
				}
				param.Set(tags)
			}
		case HintFloat:
			if params == nil {
				param.Set(param.Default.(float64))
				continue
			}
			if v, err := utils.Float64(params, key, param.Default.(float64)); err == nil {
				param.Set(v)
			}
		case HintGroups:
			if params == nil {
				param.Set(param.Default.([]GroupKey))
				continue
			}
			if v, ok := params[key]; ok {
				if keys, ok := v.([]GroupKey); ok {
					param.Set(keys)
					continue
				}
			}
			if v, err := utils.StringSlice(params, key, []string{}); err == nil {
				keys := make([]GroupKey, len(v))
				for i, s := range v {
					keys[i] = GroupKey(s)
				}
				param.Set(keys)
			}
		case HintItemTemplate:
			// Without a saved template the item keeps the one it was built from.
			if v, ok := params[key].(ItemTemplate); ok {
				param.Set(v)
			}
		}
	}

}
