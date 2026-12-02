package types

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/dice"
)

var SpellSlotTable = [21][10]int{
	1:  {1: 2},
	2:  {1: 3},
	3:  {1: 4, 2: 2},
	4:  {1: 4, 2: 3},
	5:  {1: 4, 2: 3, 3: 2},
	6:  {1: 4, 2: 3, 3: 3},
	7:  {1: 4, 2: 3, 3: 3, 4: 1},
	8:  {1: 4, 2: 3, 3: 3, 4: 2},
	9:  {1: 4, 2: 3, 3: 3, 4: 3, 5: 1},
	10: {1: 4, 2: 3, 3: 3, 4: 3, 5: 2},
	11: {1: 4, 2: 3, 3: 3, 4: 3, 5: 2, 6: 1},
	12: {1: 4, 2: 3, 3: 3, 4: 3, 5: 2, 6: 1},
	13: {1: 4, 2: 3, 3: 3, 4: 3, 5: 2, 6: 1, 7: 1},
	14: {1: 4, 2: 3, 3: 3, 4: 3, 5: 2, 6: 1, 7: 1},
	15: {1: 4, 2: 3, 3: 3, 4: 3, 5: 2, 6: 1, 7: 1, 8: 1},
	16: {1: 4, 2: 3, 3: 3, 4: 3, 5: 2, 6: 1, 7: 1, 8: 1},
	17: {1: 4, 2: 3, 3: 3, 4: 3, 5: 2, 6: 1, 7: 1, 8: 1, 9: 1},
	18: {1: 4, 2: 3, 3: 3, 4: 3, 5: 2, 6: 1, 7: 1, 8: 1, 9: 1},
	19: {1: 4, 2: 3, 3: 3, 4: 3, 5: 2, 6: 2, 7: 1, 8: 1, 9: 1},
	20: {1: 4, 2: 3, 3: 3, 4: 3, 5: 2, 6: 2, 7: 2, 8: 1, 9: 1},
}

type SpellSlotState struct {
	SlotsCurrent [10]int // slot level -> current available
}

type SpellcastingProficiency int

const (
	NonCaster SpellcastingProficiency = iota
	HalfCaster
	FullCaster
)

// SpellSourceKey identifies the source of spellcasting ability
type SpellSourceKey string

const (
	SpellSourceClassSorcerer SpellSourceKey = "class.sorcerer"
	SpellSourceClassRanger   SpellSourceKey = "class.ranger"
	SpellSourceClassBard     SpellSourceKey = "class.bard"
	SpellSourceClassCleric   SpellSourceKey = "class.cleric"
	SpellSourceClassWizard   SpellSourceKey = "class.wizard"
)

func (s SpellSourceKey) String() string {
	return string(s)
}

// SpellSourceKeyFromString returns the declared spell source named s
func SpellSourceKeyFromString(s string) (SpellSourceKey, error) {
	switch value := SpellSourceKey(s); value {
	case SpellSourceClassSorcerer,
		SpellSourceClassRanger,
		SpellSourceClassBard,
		SpellSourceClassCleric,
		SpellSourceClassWizard:
		return value, nil
	default:
		return "", fmt.Errorf("unknown spell source %q", s)
	}
}

// ToString returns the stable name used in content and saves
func (p SpellcastingProficiency) ToString() string {
	switch p {
	case NonCaster:
		return "none"
	case HalfCaster:
		return "half"
	case FullCaster:
		return "full"
	default:
		return "unknown"
	}
}

func SpellcastingProficiencyFromString(s string) (SpellcastingProficiency, error) {
	switch s {
	case "none":
		return NonCaster, nil
	case "half":
		return HalfCaster, nil
	case "full":
		return FullCaster, nil
	default:
		return NonCaster, fmt.Errorf("unknown spellcasting proficiency %q", s)
	}
}

func (p SpellcastingProficiency) MarshalText() ([]byte, error) {
	return []byte(p.ToString()), nil
}

func (p *SpellcastingProficiency) UnmarshalText(text []byte) error {
	proficiency, err := SpellcastingProficiencyFromString(string(text))
	if err != nil {
		return err
	}
	*p = proficiency
	return nil
}

// SpellcastingProfile defines how an actor casts spells from a source
type SpellcastingProfile struct {
	Source      SpellSourceKey
	Ability     Stat // Which ability score for DC (INT/CHA/WIS)
	Proficiency SpellcastingProficiency
}

type SpellcastingProgression struct {
	Cantrips            int
	PreparedSpells      int
	SorceryPoints       int
	EldritchInvocations int
	SlotLevel           int // warlock only
	SpellSlots          int // warlock only
	ChannelDivinity     int
}

type Scaling struct {
	ByCasterLevel      bool
	BySpellLevel       bool
	DicePerSpellLevel  map[int]dice.Dice
	DicePerCasterLevel map[int]dice.Dice
	TargetPerLevel     map[int]int
	DurationPerLevel   map[int]Duration
	BaseDmgPerLevel    map[int]int
}

type SpellSchool string

const (
	SpellSchoolAbjuration    SpellSchool = "spell.school.abjuration"
	SpellSchoolConjuration   SpellSchool = "spell.school.conjuration"
	SpellSchoolDivination    SpellSchool = "spell.school.divination"
	SpellSchoolEnchantment   SpellSchool = "spell.school.enchantment"
	SpellSchoolEvocation     SpellSchool = "spell.school.evocation"
	SpellSchoolIllusion      SpellSchool = "spell.school.illusion"
	SpellSchoolNecromancy    SpellSchool = "spell.school.necromancy"
	SpellSchoolTransmutation SpellSchool = "spell.school.transmutation"
)

// SpellSchoolFromString returns the declared spell school named s
func SpellSchoolFromString(s string) (SpellSchool, error) {
	switch value := SpellSchool(s); value {
	case SpellSchoolAbjuration,
		SpellSchoolConjuration,
		SpellSchoolDivination,
		SpellSchoolEnchantment,
		SpellSchoolEvocation,
		SpellSchoolIllusion,
		SpellSchoolNecromancy,
		SpellSchoolTransmutation:
		return value, nil
	default:
		return "", fmt.Errorf("unknown spell school %q", s)
	}
}
