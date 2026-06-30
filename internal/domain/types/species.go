package types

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
