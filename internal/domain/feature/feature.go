package feature

import "github.com/dbd/ShellQuest/internal/domain/types"

type Feature interface {
	Type() types.FeatureKey
	ID() types.FeatureInstanceID
	Name() string
	Priority() int // higher runs first, default 0
}

// SaveableFeature is a feature whose state is persisted through ToParams.
type SaveableFeature interface {
	Feature
	types.Saveable
}

type FeatureSpec struct {
	Type   types.FeatureKey
	ID     types.FeatureInstanceID
	Params map[string]any
}
