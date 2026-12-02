package types

import "fmt"

// ClassKey identifies a character class for progression purposes
type ClassKey string

const (
	ClassUnknown   ClassKey = "class.unknown"
	ClassBarbarian ClassKey = "class.barbarian"
	ClassBard      ClassKey = "class.bard"
	ClassCleric    ClassKey = "class.cleric"
	ClassDruid     ClassKey = "class.druid"
	ClassFighter   ClassKey = "class.fighter"
	ClassMonk      ClassKey = "class.monk"
	ClassPaladin   ClassKey = "class.paladin"
	ClassRanger    ClassKey = "class.ranger"
	ClassRogue     ClassKey = "class.rogue"
	ClassSorcerer  ClassKey = "class.sorcerer"
	ClassWarlock   ClassKey = "class.warlock"
	ClassWizard    ClassKey = "class.wizard"
)

func ClassKeyFromString(s string) ClassKey {
	switch s {
	case "class.barbarian":
		return ClassBarbarian
	case "class.bard":
		return ClassBard
	case "class.cleric":
		return ClassCleric
	case "class.druid":
		return ClassDruid
	case "class.fighter":
		return ClassFighter
	case "class.monk":
		return ClassMonk
	case "class.paladin":
		return ClassPaladin
	case "class.ranger":
		return ClassRanger
	case "class.rogue":
		return ClassRogue
	case "class.sorcerer":
		return ClassSorcerer
	case "class.warlock":
		return ClassWarlock
	case "class.wizard":
		return ClassWizard
	default:
		return ClassUnknown

	}
}

// ClassProgress tracks a character's progress in a specific class
// PreparedSpellEntry pairs a prepared spell with the class it was prepared through.
type PreparedSpellEntry struct {
	SpellKey SpellKey
	ClassKey ClassKey
}

type ResourceKey string

const (
	ResourceSecondWind  ResourceKey = "resource.second_wind"
	ResourceRage        ResourceKey = "resource.rage"
	ResourceActionSurge ResourceKey = "resource.action_surge"
)

type Resource struct {
	Used int
	Uses int
}

type ClassProgress struct {
	Class          ClassKey
	Level          int
	KnownSpells    []SpellKey
	PreparedSpells []SpellKey
	Resources      map[ResourceKey]*Resource
}

// ResourceKeyFromString returns the declared resource key named s
func ResourceKeyFromString(s string) (ResourceKey, error) {
	switch value := ResourceKey(s); value {
	case ResourceSecondWind,
		ResourceRage,
		ResourceActionSurge:
		return value, nil
	default:
		return "", fmt.Errorf("unknown resource key %q", s)
	}
}
