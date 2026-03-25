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
	Value   any
	Default any
	Hint    ParamHint
}

type Params map[string]Param

type Saveable interface {
	ToParams() Params
}
