package feature

import "github.com/dbd/ShellQuest/internal/domain/types"

type Feature interface {
	Type() types.FeatureKey
	ID() types.FeatureInstanceID
	Name() string
	types.Saveable
}

type FeatureSpec struct {
	Type   types.FeatureKey
	ID     types.FeatureInstanceID
	Params map[string]any
}
