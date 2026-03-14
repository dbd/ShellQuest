package items

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

type ArmorItem struct {
	id      types.ItemInstanceID
	name    string
	spec    types.ItemTemplate
	feature *types.FeatureInstanceID
}

func NewArmor(spec types.ItemTemplate) (*ArmorItem, error) {
	id := types.NewItemInstanceID()
	if spec.Armor == nil {
		return nil, fmt.Errorf("item template has a nil armor spec")
	}
	return &ArmorItem{id: id, name: spec.BaseName, spec: spec}, nil
}

// Item methods
func (i ArmorItem) Name() string             { return i.name }
func (i ArmorItem) ID() types.ItemInstanceID { return i.id }
func (i ArmorItem) Type() types.ItemCategory { return types.ItemArmor }

func (i ArmorItem) Rarity() types.Rarity {
	return i.spec.Rarity
}

func (i ArmorItem) Weight() int {
	return i.spec.Weight
}

// Armor specific
func (i ArmorItem) Category() types.ArmorCategory {
	return i.spec.Armor.Category
}

func (i ArmorItem) AC() int {
	return i.spec.Armor.AC
}

func (i ArmorItem) Strength() int {
	return i.spec.Armor.Strenth
}

func (i ArmorItem) Stealth() bool {
	return i.spec.Armor.Stealth
}

func (i ArmorItem) Tags() types.Tags {
	return i.spec.Armor.Tags
}

func (i *ArmorItem) GrantedFeature() *types.FeatureInstanceID { return i.feature }

func (i *ArmorItem) SetGrantedFeature(id types.FeatureInstanceID) {
	i.feature = &id
}

func (i *ArmorItem) ClearGrantedFeature() {
	i.feature = nil
}
