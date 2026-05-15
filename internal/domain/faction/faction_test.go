package faction

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TestNew(t *testing.T) {
	g := New(types.GroupKeyGoblin, "Goblin", types.GroupKeyAdventurer)
	if g.Key() != types.GroupKeyGoblin {
		t.Errorf("Key: want GroupKeyGoblin, got %v", g.Key())
	}
	if g.Name() != "Goblin" {
		t.Errorf("Name: want %q, got %q", "Goblin", g.Name())
	}
}

func TestIsHostileTo(t *testing.T) {
	enemy := New(types.GroupKeyAdventurer, "Adventurer")
	friend := New(types.GroupKeyTownsfolk, "Townsfolk")

	goblin := New(types.GroupKeyGoblin, "Goblin", types.GroupKeyAdventurer)

	if !goblin.IsHostileTo([]Group{enemy}) {
		t.Error("IsHostileTo: goblin should be hostile to adventurer")
	}
	if goblin.IsHostileTo([]Group{friend}) {
		t.Error("IsHostileTo: goblin should not be hostile to townsfolk")
	}
	if goblin.IsHostileTo([]Group{}) {
		t.Error("IsHostileTo: empty group list should not be hostile")
	}
}

func TestIsHostileTo_MultipleGroups(t *testing.T) {
	adv := New(types.GroupKeyAdventurer, "Adventurer")
	twn := New(types.GroupKeyTownsfolk, "Townsfolk")
	goblin := New(types.GroupKeyGoblin, "Goblin", types.GroupKeyAdventurer)

	if !goblin.IsHostileTo([]Group{twn, adv}) {
		t.Error("IsHostileTo: should detect hostility when hostile group is in list")
	}
}

func TestLookup(t *testing.T) {
	cases := []struct {
		key  types.GroupKey
		name string
	}{
		{types.GroupKeyGoblin, "Goblin"},
		{types.GroupKeyBandit, "Bandit"},
		{types.GroupKeyGuard, "Guard"},
		{types.GroupKeyAdventurer, "Adventurer"},
		{types.GroupKeyTownsfolk, "Townsfolk"},
		{types.GroupKeyNeutral, "Neutral"},
		{types.GroupKeyUndead, "Undead"},
		{types.GroupKeyBeast, "Beast"},
		{types.GroupKeyCivilized, "Civilized"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g, ok := Lookup(c.key)
			if !ok {
				t.Fatalf("Lookup(%v): want ok=true", c.key)
			}
			if g.Name() != c.name {
				t.Errorf("Name: want %q, got %q", c.name, g.Name())
			}
		})
	}
}

func TestLookup_Unknown(t *testing.T) {
	_, ok := Lookup("unknown.group")
	if ok {
		t.Error("Lookup(unknown): want ok=false")
	}
}

func TestPredefinedGroups_Hostility(t *testing.T) {
	if !Goblin.IsHostileTo([]Group{Adventurer}) {
		t.Error("Goblin should be hostile to Adventurer")
	}
	if !Bandit.IsHostileTo([]Group{Guard}) {
		t.Error("Bandit should be hostile to Guard")
	}
	if !Guard.IsHostileTo([]Group{Goblin}) {
		t.Error("Guard should be hostile to Goblin")
	}
	if Adventurer.IsHostileTo([]Group{Goblin}) {
		t.Error("Adventurer should not be hostile to Goblin")
	}
	if !Undead.IsHostileTo([]Group{Adventurer}) {
		t.Error("Undead should be hostile to Adventurer")
	}
}
