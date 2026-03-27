package items

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type WeaponItem struct {
	id      types.ItemInstanceID
	name    string
	spec    types.ItemTemplate
	feature *types.FeatureInstanceID
}

func NewWeapon(spec types.ItemTemplate) (*WeaponItem, error) {
	id := types.NewItemInstanceID()
	if spec.Weapon == nil {
		return nil, fmt.Errorf("item template has a nil weapon spec")
	}
	return &WeaponItem{id: id, name: spec.BaseName, spec: spec}, nil
}

// Item methods
func (i *WeaponItem) ID() types.ItemInstanceID { return i.id }
func (i *WeaponItem) Name() string             { return i.name }
func (i *WeaponItem) Type() types.ItemCategory { return types.ItemWeapon }

func (i *WeaponItem) Rarity() types.Rarity {
	return i.spec.Rarity
}

func (i *WeaponItem) Weight() int {
	return i.spec.Weight
}

// Weapon specific
func (i *WeaponItem) Category() types.WeaponCategory {
	return i.spec.Weapon.Category
}

func (i *WeaponItem) BaseDamage() int {
	return i.spec.Weapon.BaseDamage
}

func (i *WeaponItem) RollDamage() dice.Dice {
	return i.spec.Weapon.DamageDice
}

func (i *WeaponItem) Tags() types.Tags {
	return i.spec.Weapon.Tags
}

func (i *WeaponItem) ToHit() int {
	return i.spec.Weapon.ToHit
}

func (i *WeaponItem) Range() (types.DistanceFeet, types.DistanceFeet) {
	return i.spec.Weapon.RangeNormal, i.spec.Weapon.RangeLong
}

func (i *WeaponItem) GrantedFeature() *types.FeatureInstanceID { return i.feature }

func (i *WeaponItem) SetGrantedFeature(id types.FeatureInstanceID) {
	i.feature = &id
}

func (i *WeaponItem) ClearGrantedFeature() {
	i.feature = nil
}

func (i *WeaponItem) ToParams() types.Params {
	params := types.Params{
		"id": {
			Default: types.InvalidItemInstanceID,
			Hint:    types.HintInt,
			Get:     func() any { return i.id },
			Set:     func(v any) { i.id = v.(types.ItemInstanceID) },
		},
		"name": {
			Default: "",
			Hint:    types.HintString,
			Get:     func() any { return i.name },
			Set:     func(v any) { i.name = v.(string) },
		},
		"spec": {
			Default: "",
			Hint:    types.HintItemTemplate,
			Get:     func() any { return i.spec },
			Set:     func(v any) { i.spec = v.(types.ItemTemplate) },
		},
	}
	return params
}
