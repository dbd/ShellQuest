package faction

import "github.com/dbd/ShellQuest/internal/domain/types"

var (
	Goblin     Group = New(types.GroupKeyGoblin, "Goblin", types.GroupKeyAdventurer, types.GroupKeyGuard, types.GroupKeyTownsfolk)
	Bandit     Group = New(types.GroupKeyBandit, "Bandit", types.GroupKeyAdventurer, types.GroupKeyGuard, types.GroupKeyTownsfolk)
	Guard      Group = New(types.GroupKeyGuard, "Guard", types.GroupKeyGoblin, types.GroupKeyBandit)
	Adventurer Group = New(types.GroupKeyAdventurer, "Adventurer")
	Townsfolk  Group = New(types.GroupKeyTownsfolk, "Townsfolk")
	Neutral    Group = New(types.GroupKeyNeutral, "Neutral")
	Undead     Group = New(types.GroupKeyUndead, "Undead", types.GroupKeyAdventurer, types.GroupKeyGuard, types.GroupKeyTownsfolk, types.GroupKeyCivilized)
	Beast      Group = New(types.GroupKeyBeast, "Beast")
	Civilized  Group = New(types.GroupKeyCivilized, "Civilized")
)

func Lookup(k types.GroupKey) (Group, bool) {
	switch k {
	case types.GroupKeyGoblin:
		return Goblin, true
	case types.GroupKeyBandit:
		return Bandit, true
	case types.GroupKeyGuard:
		return Guard, true
	case types.GroupKeyAdventurer:
		return Adventurer, true
	case types.GroupKeyTownsfolk:
		return Townsfolk, true
	case types.GroupKeyNeutral:
		return Neutral, true
	case types.GroupKeyUndead:
		return Undead, true
	case types.GroupKeyBeast:
		return Beast, true
	case types.GroupKeyCivilized:
		return Civilized, true
	default:
		return nil, false
	}
}
