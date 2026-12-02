package fixtures

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/specs/class"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func Wizard() class.ClassSpec {
	return class.ClassSpec{
		Key:            types.ClassWizard,
		Name:           "Wizard",
		HitDie:         dice.D6,
		PrimaryAbility: types.Intelligence,
		SpellcastingProfile: types.SpellcastingProfile{
			Source:      types.SpellSourceClassWizard,
			Ability:     types.Intelligence,
			Proficiency: types.FullCaster,
		},
		GrantedProficiency: types.Tags{
			types.WeaponCategorySimple:    true,
			types.SavingThrowIntelligence: true,
			types.SavingThrowWisdom:       true,
		},
		EligibleSpells: map[int][]types.SpellKey{
			0: {
				types.SpellFireBolt,
			},
			1: {
				types.SpellBurningHands,
				types.SpellMagicMissile,
				types.SpellShield,
				types.SpellThunderwave,
			},
		},
		Progression: []class.LevelGrant{
			{
				Level: 1,
				SpellcastingProgression: types.SpellcastingProgression{
					Cantrips:       3,
					PreparedSpells: 4,
				},
			},
			{
				Level: 2,
				SpellcastingProgression: types.SpellcastingProgression{
					Cantrips:       3,
					PreparedSpells: 5,
				},
			},
			{
				Level: 3,
				SpellcastingProgression: types.SpellcastingProgression{
					Cantrips:       3,
					PreparedSpells: 6,
				},
			},
		},
	}
}
