package dummies

import (
	"github.com/dbd/ShellQuest/internal/domain/feature"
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
				Level: 1,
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

func NewBarbarian(factory *state.Factory) (*state.Actor, error) {
	ac := map[string]any{
		"name":          "Bonk",
		"hp":            34,
		"maxHp":         34,
		"baseMoveSpeed": 30,
		"cr":            10,
		"groups":        []types.GroupKey{types.GroupKeyAdventurer},
		"stats": types.Stats{
			Str: 15,
			Dex: 10,
			Con: 14,
			Int: 8,
			Wis: 10,
			Cha: 8,
		},
		"classes": map[types.ClassKey]types.ClassProgress{
			types.ClassBarbarian: {
				Class: types.ClassBarbarian,
				Level: 3,
				Resources: map[types.ResourceKey]*types.Resource{
					types.ResourceRage: {Used: 0, Uses: 3},
				},
			},
		},
		"features": []feature.FeatureSpec{
			{Type: types.FeatureRage},
		},
	}
	return NewActor(factory, ac)
}

func NewFighter(factory *state.Factory) (*state.Actor, error) {
	ac := map[string]any{
		"name":          "Egg",
		"hp":            34,
		"maxHp":         34,
		"baseMoveSpeed": 30,
		"groups":        []types.GroupKey{types.GroupKeyAdventurer},
		"stats": types.Stats{
			Str: 15,
			Dex: 10,
			Con: 14,
			Int: 8,
			Wis: 10,
			Cha: 8,
		},
		"classes": map[types.ClassKey]types.ClassProgress{
			types.ClassFighter: {
				Class: types.ClassFighter,
				Level: 3,
				Resources: map[types.ResourceKey]*types.Resource{
					types.ResourceSecondWind: {Used: 0, Uses: 3},
				},
			},
		},
		"features": []feature.FeatureSpec{
			{Type: types.FeatureTacticalMind},
			{Type: types.FeatureSecondWind},
			{Type: types.FeatureActionSurge, Params: map[string]any{"used": 0, "uses": 10}},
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
		"cr":            10,
		"groups":        []types.GroupKey{types.GroupKeyGoblin},
		"species":       types.SpeciesGoblin,
	}
	return NewActor(factory, ac)
}
