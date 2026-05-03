package client

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/specs/spell"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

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
	Spec     spell.SpellSpec
}

func (t SpellItem) Title() string       { return t.Name }
func (t SpellItem) Description() string { return fmt.Sprintf("%s", t.Spec.Description) }
func (t SpellItem) FilterValue() string { return t.Name }
