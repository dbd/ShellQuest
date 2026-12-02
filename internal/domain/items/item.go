package items

import (
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type Item struct {
	id   types.ItemInstanceID
	name string
	key  types.ItemKey
	spec types.ItemTemplate
}

func NewItem(spec types.ItemTemplate) (*Item, error) {
	id := types.NewItemInstanceID()
	return &Item{id: id, name: spec.BaseName, spec: spec}, nil
}

// Item methods
func (i *Item) Name() string             { return i.name }
func (i *Item) ID() types.ItemInstanceID { return i.id }
func (i *Item) Type() types.ItemCategory { return types.ItemItem }

// Key returns the item's own key when one is set, otherwise its template's key.
func (i *Item) Key() types.ItemKey {
	if i.key != "" {
		return i.key
	}
	return i.spec.Key
}

func (i *Item) Rarity() types.Rarity {
	return i.spec.Rarity
}

func (i *Item) Weight() int {
	return i.spec.Weight
}

func (i *Item) ToParams() types.Params {
	getTags := func() any {
		if i.spec.Armor != nil {
			return i.spec.Armor.Tags
		}
		if i.spec.Weapon != nil {
			return i.spec.Weapon.Tags
		}
		return nil
	}
	setTags := func(v any) {
		if i.spec.Armor != nil {
			tags := v.(types.Tags)
			for tag := range tags {
				i.spec.Armor.Tags.Add(tag)
			}
		}
		if i.spec.Weapon != nil {
			tags := v.(types.Tags)
			for tag := range tags {
				i.spec.Weapon.Tags.Add(tag)
			}
		}
	}
	idSet := func(v any) {
		id := types.ItemInstanceID(v.(uint64))
		if id == types.InvalidItemInstanceID || v == 0 {
			id = types.NewItemInstanceID()
		}
		i.id = id
	}
	params := types.Params{
		"id": {
			Default: uint64(0),
			Hint:    types.HintID,
			Get:     func() any { return uint64(i.id) },
			Set:     idSet,
		},
		"name": {
			Default: i.name,
			Hint:    types.HintString,
			Get:     func() any { return i.name },
			Set:     func(v any) { i.name = v.(string) },
		},
		"key": {
			Default: "",
			Hint:    types.HintString,
			Get:     func() any { return string(i.key) },
			Set:     func(v any) { i.key = types.ItemKey(v.(string)) },
		},
		"tags": {
			Default: types.Tags{},
			Hint:    types.HintTags,
			Get:     getTags,
			Set:     setTags,
		},
	}
	return params
}
