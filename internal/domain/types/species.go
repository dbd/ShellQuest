package types

import "fmt"

type SpeciesKey string

const (
	SpeciesUnknown SpeciesKey = "species.unknown"

	SpeciesHuman SpeciesKey = "species.human"

	SpeciesElfDrow SpeciesKey = "species.elf.drow"
	SpeciesElfHigh SpeciesKey = "species.elf.high"
	SpeciesElfWood SpeciesKey = "species.elf.wood"

	SpeciesGoblin SpeciesKey = "species.goblin"
)

type Language string

const (
	LanaguageUnknown Language = "language.unknown"

	LanaguageCommon   Language = "language.common"
	LanaguageElvish   Language = "language.elvish"
	LanaguageGoblin   Language = "language.goblin"
	LanaguageDraconic Language = "language.draconic"
)

type SpeciesType string

const (
	SpeciesTypeUnknown SpeciesType = "species_type.unknown"

	SpeciesTypeHumanoid SpeciesType = "species_type.humanoid"
	SpeciesTypeBeast    SpeciesType = "species_type.beast"
	SpeciesTypeFey      SpeciesType = "species_type.fey"
	SpeciesTypeDragon   SpeciesType = "species_type.dragon"
)

type Alignment int

const (
	AlignmentUnknown Alignment = iota
	AlignmentLawfulGood
	AlignmentLawfulNeutral
	AlignmentLawfulEvil
	AlignmentNeutralGood
	AlignmentNeutral
	AlignmentNeutralEvil
	AlignmentChaoticGood
	AlignmentChaoticNeutral
	AlignmentChaoticEvil
)

type Size int

const (
	SizeUnknown Size = iota
	SizeTiny
	SizeSmall
	SizeMedium
	SizeLarge
	SizeHuge
	SizeGargantuan
)

// SpeciesKeyFromString returns the declared species key named s
func SpeciesKeyFromString(s string) (SpeciesKey, error) {
	switch value := SpeciesKey(s); value {
	case SpeciesHuman,
		SpeciesElfDrow,
		SpeciesElfHigh,
		SpeciesElfWood,
		SpeciesGoblin:
		return value, nil
	default:
		return "", fmt.Errorf("unknown species key %q", s)
	}
}

// LanguageFromString returns the declared language named s
func LanguageFromString(s string) (Language, error) {
	switch value := Language(s); value {
	case LanaguageCommon,
		LanaguageElvish,
		LanaguageGoblin,
		LanaguageDraconic:
		return value, nil
	default:
		return "", fmt.Errorf("unknown language %q", s)
	}
}

// SpeciesTypeFromString returns the declared species type named s
func SpeciesTypeFromString(s string) (SpeciesType, error) {
	switch value := SpeciesType(s); value {
	case SpeciesTypeHumanoid,
		SpeciesTypeBeast,
		SpeciesTypeFey,
		SpeciesTypeDragon:
		return value, nil
	default:
		return "", fmt.Errorf("unknown species type %q", s)
	}
}

// ToString returns the stable name used in content and saves
func (a Alignment) ToString() string {
	switch a {
	case AlignmentUnknown:
		return "unknown"
	case AlignmentLawfulGood:
		return "lawful_good"
	case AlignmentLawfulNeutral:
		return "lawful_neutral"
	case AlignmentLawfulEvil:
		return "lawful_evil"
	case AlignmentNeutralGood:
		return "neutral_good"
	case AlignmentNeutral:
		return "neutral"
	case AlignmentNeutralEvil:
		return "neutral_evil"
	case AlignmentChaoticGood:
		return "chaotic_good"
	case AlignmentChaoticNeutral:
		return "chaotic_neutral"
	case AlignmentChaoticEvil:
		return "chaotic_evil"
	default:
		return "unknown"
	}
}

func AlignmentFromString(s string) (Alignment, error) {
	switch s {
	case "unknown":
		return AlignmentUnknown, nil
	case "lawful_good":
		return AlignmentLawfulGood, nil
	case "lawful_neutral":
		return AlignmentLawfulNeutral, nil
	case "lawful_evil":
		return AlignmentLawfulEvil, nil
	case "neutral_good":
		return AlignmentNeutralGood, nil
	case "neutral":
		return AlignmentNeutral, nil
	case "neutral_evil":
		return AlignmentNeutralEvil, nil
	case "chaotic_good":
		return AlignmentChaoticGood, nil
	case "chaotic_neutral":
		return AlignmentChaoticNeutral, nil
	case "chaotic_evil":
		return AlignmentChaoticEvil, nil
	default:
		return AlignmentUnknown, fmt.Errorf("unknown alignment %q", s)
	}
}

func (a Alignment) MarshalText() ([]byte, error) {
	return []byte(a.ToString()), nil
}

func (a *Alignment) UnmarshalText(text []byte) error {
	alignment, err := AlignmentFromString(string(text))
	if err != nil {
		return err
	}
	*a = alignment
	return nil
}

// ToString returns the stable name used in content and saves
func (s Size) ToString() string {
	switch s {
	case SizeUnknown:
		return "unknown"
	case SizeTiny:
		return "tiny"
	case SizeSmall:
		return "small"
	case SizeMedium:
		return "medium"
	case SizeLarge:
		return "large"
	case SizeHuge:
		return "huge"
	case SizeGargantuan:
		return "gargantuan"
	default:
		return "unknown"
	}
}

func SizeFromString(s string) (Size, error) {
	switch s {
	case "unknown":
		return SizeUnknown, nil
	case "tiny":
		return SizeTiny, nil
	case "small":
		return SizeSmall, nil
	case "medium":
		return SizeMedium, nil
	case "large":
		return SizeLarge, nil
	case "huge":
		return SizeHuge, nil
	case "gargantuan":
		return SizeGargantuan, nil
	default:
		return SizeUnknown, fmt.Errorf("unknown size %q", s)
	}
}

func (s Size) MarshalText() ([]byte, error) {
	return []byte(s.ToString()), nil
}

func (s *Size) UnmarshalText(text []byte) error {
	size, err := SizeFromString(string(text))
	if err != nil {
		return err
	}
	*s = size
	return nil
}
