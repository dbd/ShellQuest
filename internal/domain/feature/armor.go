package feature

import (
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// Rage implements the Rogue's Rage feature
type Armor struct {
	id     types.FeatureInstanceID
	itemID types.ItemInstanceID
	armor  items.Armor
}

// NewRage creates a new Rage feature instance
func NewArmor(itemID types.ItemInstanceID, armor items.Armor) *Armor {
	return &Armor{
		id:     types.NewFeatureInstanceID(),
		itemID: itemID,
		armor:  armor,
	}
}

// Type returns the feature type
func (f *Armor) Type() types.FeatureKey {
	return types.FeatureArmor
}

// ID returns the instance ID
func (f *Armor) ID() types.FeatureInstanceID {
	return f.id
}

// Name returns the feature name
func (f *Armor) Name() string {
	return f.armor.Name()
}

// Priority returns execution priority (default)
func (f *Armor) Priority() int {
	return 0
}

// ToParams exposes only the id; armor features are re-derived from the
// actor's equipment rather than saved.
func (f *Armor) ToParams() types.Params {
	return types.Params{
		"id": {
			Default: uint64(f.id),
			Hint:    types.HintID,
			Get:     func() any { return uint64(f.id) },
			Set:     func(v any) { f.id = types.FeatureInstanceID(v.(uint64)) },
		},
	}
}

// Fictional stub for later when armor can modify
// AC in a non flat bonus way
// func (f *Armor) ModifyAC(actx *hooks.??) error {
// 	return nil
// }
