package levelOne

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/specs/spell"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type spellCase struct {
	fn         func() spell.SpellSpec
	key        types.SpellKey
	name       string
	damageType types.DamageType
	school     types.SpellSchool
	directDmg  bool
	hasSave    bool
	saveStat   types.Stat
	tags       []types.Tag
}

func TestLevelOneSpells(t *testing.T) {
	cases := []spellCase{
		{
			fn:         BurningHands,
			key:        types.SpellBurningHands,
			name:       "Burning Hands",
			damageType: types.DamageFire,
			school:     types.SpellSchoolEvocation,
			directDmg:  true,
			hasSave:    true,
			saveStat:   types.Dexterity,
			tags:       []types.Tag{types.DamageFire},
		},
		{
			fn:         MagicMissile,
			key:        types.SpellMagicMissile,
			name:       "Magic Missile",
			damageType: types.DamageForce,
			school:     types.SpellSchoolEvocation,
			directDmg:  true,
			tags:       []types.Tag{types.DamageForce, types.AttackRanged},
		},
		{
			fn:         Thunderwave,
			key:        types.SpellThunderwave,
			name:       "Thunderwave",
			damageType: types.DamageThunder,
			school:     types.SpellSchoolEvocation,
			directDmg:  true,
			hasSave:    true,
			saveStat:   types.Constitution,
			tags:       []types.Tag{types.DamageThunder},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := c.fn()
			if s.Key != c.key {
				t.Errorf("key: want %v, got %v", c.key, s.Key)
			}
			if s.Name != c.name {
				t.Errorf("name: want %q, got %q", c.name, s.Name)
			}
			if s.Level != 1 {
				t.Errorf("level: want 1, got %d", s.Level)
			}
			if s.Cost != types.CostAction {
				t.Errorf("cost: want CostAction, got %v", s.Cost)
			}
			if s.DamageType != c.damageType {
				t.Errorf("damageType: want %v, got %v", c.damageType, s.DamageType)
			}
			if s.School != c.school {
				t.Errorf("school: want %v, got %v", c.school, s.School)
			}
			if s.DirectDamage != c.directDmg {
				t.Errorf("directDamage: want %v, got %v", c.directDmg, s.DirectDamage)
			}
			if c.hasSave {
				if s.SavingThrow == nil {
					t.Fatalf("savingThrow: want non-nil")
				}
				if s.SavingThrow.Stat != c.saveStat {
					t.Errorf("savingThrow.Stat: want %v, got %v", c.saveStat, s.SavingThrow.Stat)
				}
			} else if s.SavingThrow != nil {
				t.Errorf("savingThrow: want nil, got %+v", s.SavingThrow)
			}
			for _, tag := range c.tags {
				if !s.Tags.Has(tag) {
					t.Errorf("missing tag %v", tag)
				}
			}
		})
	}
}
