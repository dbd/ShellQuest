package class

import (
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// UnarmoredDefense implements the Barbarian and Monk's UnarmoredDefense class feature
type UnarmoredDefense struct {
	id       types.FeatureInstanceID
	classKey types.ClassKey
}

// NewUnarmoredDefense creates a new UnarmoredDefense feature instance
func NewUnarmoredDefense(ctx feature.Ctx) feature.Feature {
	return &UnarmoredDefense{
		id:       ctx.InstanceID(),
		classKey: ctx.ClassKey,
	}
}

// Type returns the feature type
func (f *UnarmoredDefense) Type() types.FeatureKey {
	return types.FeatureUnarmoredDefense
}

// ID returns the instance ID
func (f *UnarmoredDefense) ID() types.FeatureInstanceID {
	return f.id
}

// Name returns the feature name
func (f *UnarmoredDefense) Name() string {
	return "UnarmoredDefense"
}

// Priority returns execution priority (default)
func (f *UnarmoredDefense) Priority() int {
	return 0
}

// ClassKey returns the class key
func (f *UnarmoredDefense) ClassKey() types.ClassKey {
	return f.classKey
}

func (f *UnarmoredDefense) ToParams() types.Params {
	idSet := func(v any) {
		id := types.FeatureInstanceID(v.(uint64))
		if id == types.InvalidFeatureInstanceID {
			id = types.NewFeatureInstanceID()
		}
		f.id = id
	}
	return types.Params{
		"id": {
			Default: uint64(f.id),
			Hint:    types.HintID,
			Get:     func() any { return uint64(f.id) },
			Set:     idSet,
		},
		"class": {
			Default: string(f.classKey),
			Hint:    types.HintString,
			Get:     func() any { return f.classKey },
			Set:     func(v any) { f.classKey = types.ClassKeyFromString(v.(string)) },
		},
	}
}

func (f *UnarmoredDefense) ModifyAC(actx *hooks.ArmorClassCtx) error {
	switch f.classKey {
	case types.ClassBarbarian:
		if !actx.HasArmor {
			actx.AC = 10 + actx.Stats.Modifier(types.Dexterity) + actx.Stats.Modifier(types.Constitution)
		}
	case types.ClassMonk:
		if !actx.HasArmor && !actx.HasShield {
			actx.AC = 10 + actx.Stats.Modifier(types.Dexterity) + actx.Stats.Modifier(types.Wisdom)
		}
	}
	return nil
}
