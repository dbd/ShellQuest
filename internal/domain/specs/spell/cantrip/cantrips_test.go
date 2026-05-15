package cantrip

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/specs/spell"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type cantripCase struct {
	fn         func() spell.SpellSpec
	key        types.SpellKey
	name       string
	damageType types.DamageType
	school     types.SpellSchool
	attackRoll bool
	tags       []types.Tag
}

func TestCantripSpells(t *testing.T) {
	cases := []cantripCase{
		{
			fn:         FireBolt,
			key:        types.SpellFireBolt,
			name:       "Fire Bolt",
			damageType: types.DamageFire,
			school:     types.SpellSchoolEvocation,
			attackRoll: true,
			tags:       []types.Tag{types.DamageFire, types.AttackRanged},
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
			if s.Level != 0 {
				t.Errorf("level: want 0 (cantrip), got %d", s.Level)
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
			if s.AttackRoll != c.attackRoll {
				t.Errorf("attackRoll: want %v, got %v", c.attackRoll, s.AttackRoll)
			}
			for _, tag := range c.tags {
				if !s.Tags.Has(tag) {
					t.Errorf("missing tag %v", tag)
				}
			}
		})
	}
}
