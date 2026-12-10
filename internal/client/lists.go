package client

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/specs/spell"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/game"
)

type InventoryItem struct {
	game.InventoryItem
}

func (i InventoryItem) Title() string { return i.Name }
func (i InventoryItem) Description() string {
	cat := i.Category.String()
	if i.Equipped {
		return cat + " · Equipped"
	}
	return cat
}
func (i InventoryItem) FilterValue() string { return i.Name }

type TargetItem struct {
	Name     string
	ID       types.ActorID
	Distance types.DistanceTiles
}

func (t TargetItem) Title() string       { return t.Name }
func (t TargetItem) Description() string { return fmt.Sprintf("%d ft.", t.Distance.Feet()) }
func (t TargetItem) FilterValue() string { return t.Name }

type SpellItem struct {
	Name     string
	Key      types.SpellKey
	ClassKey types.ClassKey
	Option   types.ControllerOption
	Spec     spell.SpellSpec
}

func (t SpellItem) Title() string       { return t.Name }
func (t SpellItem) Description() string { return t.Spec.Description }
func (t SpellItem) FilterValue() string { return t.Name }

// FeatureItem is an activation or reaction option in a picker. An unavailable
// option shows its reason and can't be chosen.
type FeatureItem struct {
	types.ControllerOption
}

// Title is the option's name, with the class that casts it for a spell, so
// one spell prepared in two classes shows as two options.
func (f FeatureItem) Title() string {
	if f.Class != "" {
		return fmt.Sprintf("%s (%s)", f.Name, f.Class)
	}
	return f.Name
}
func (f FeatureItem) Description() string {
	if !f.Available() {
		return "Unavailable: " + f.Unavailable
	}
	return f.ControllerOption.Description
}
func (f FeatureItem) FilterValue() string { return f.Name }

// FeatureItems wraps options for a picker.
func FeatureItems(opts []types.ControllerOption) []FeatureItem {
	items := make([]FeatureItem, len(opts))
	for i, o := range opts {
		items[i] = FeatureItem{ControllerOption: o}
	}
	return items
}
