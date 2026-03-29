package types

import "testing"

// --- Type ---

func TestRollType_String(t *testing.T) {
	data := []struct {
		in  RollType
		out string
	}{
		{RollTypeAbilityCheck, "Ability Check"},
		{RollTypeAttack, "Attack"},
		{RollTypeSavingThrow, "Saving Throw"},
		{RollTypeSkillCheck, "Skill Check"},
		{RollTypeInitiative, "Initiative"},
		{RollType(99), "Unknown"},
	}
	for _, d := range data {
		if got := d.in.String(); got != d.out {
			t.Errorf("Type(%d).String(): expected %q, got %q", d.in, d.out, got)
		}
	}
}
