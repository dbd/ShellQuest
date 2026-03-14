package items

import (
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type Item struct {
	id   types.ItemInstanceID
	name string
	spec types.ItemTemplate
}

func NewItem(spec types.ItemTemplate) (*Item, error) {
	id := types.NewItemInstanceID()
	return &Item{id: id, name: spec.BaseName, spec: spec}, nil
}

// Item methods
func (i Item) Name() string             { return i.name }
func (i Item) ID() types.ItemInstanceID { return i.id }
func (i Item) Type() types.ItemCategory { return types.ItemItem }

func (i Item) Rarity() types.Rarity {
	return i.spec.Rarity
}

func (i Item) Weight() int {
	return i.spec.Weight
}
