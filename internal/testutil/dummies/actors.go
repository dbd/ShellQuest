package dummies

import (
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func NewActor(factory *state.Factory, params map[string]any) (*state.Actor, error) {
	return factory.NewActor(params)
}

func NewWizard(factory *state.Factory) (*state.Actor, error) {
	ac := map[string]any{
		"name":          "Bobert",
		"hp":            30,
		"maxHp":         30,
		"baseMoveSpeed": 30,
		"groups":        []types.GroupKey{types.GroupKeyAdventurer},
		"classes": map[types.ClassKey]types.ClassProgress{
			types.ClassWizard: {
				Class: types.ClassWizard,
				Level: 3,
				KnownSpells: []types.SpellKey{
					types.SpellFireBolt,
					types.SpellMagicMissile,
					types.SpellThunderwave,
					types.SpellBurningHands,
				},
				PreparedSpells: []types.SpellKey{
					types.SpellFireBolt,
					types.SpellMagicMissile,
					types.SpellThunderwave,
					types.SpellBurningHands,
				},
			},
		},
		"spell_slot_state": types.SpellSlotState{
			SlotsCurrent: [10]int{10, 4, 2, 0, 0, 0, 0, 0, 0, 0},
		},
	}

	return NewActor(factory, ac)
}

func NewGoblin(factory *state.Factory) (*state.Actor, error) {
	ac := map[string]any{
		"name":          "Gorwin",
		"hp":            30,
		"maxHp":         30,
		"baseMoveSpeed": 30,
		"groups":        []types.GroupKey{types.GroupKeyGoblin},
	}
	return NewActor(factory, ac)
}
