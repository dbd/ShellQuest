package types

type ParamHint int

const (
	HintString ParamHint = iota
	HintInt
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
