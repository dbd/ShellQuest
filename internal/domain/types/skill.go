package types

type Skill string

const (
	SkillAthletics Skill = "tag.skill.athletics"

	SkillAcrobatics    Skill = "tag.skill.acrobatics"
	SkillSleightOfHand Skill = "tag.skill.sleight_of_hand"
	SkillStealth       Skill = "tag.skill.stealth"

	SkillArcana        Skill = "tag.skill.arcana"
	SkillHistory       Skill = "tag.skill.history"
	SkillInvestigation Skill = "tag.skill.investigation"
	SkillNature        Skill = "tag.skill.nature"
	SkillReligion      Skill = "tag.skill.religion"

	SkillAnimalHandling Skill = "tag.skill.animal_handling"
	SkillInsight        Skill = "tag.skill.insight"
	SkillMedicine       Skill = "tag.skill.medicine"
	SkillPerception     Skill = "tag.skill.perception"
	SkillSurvival       Skill = "tag.skill.survival"

	SkillDeception    Skill = "tag.skill.deception"
	SkillIntimidation Skill = "tag.skill.intimidation"
	SkillPerformance  Skill = "tag.skill.performance"
	SkillPersuasion   Skill = "tag.skill.persuasion"
)

func (sk Skill) String() string {
	switch sk {
	case SkillAthletics:
		return "Athletics"
	case SkillAcrobatics:
		return "Acrobatics"
	case SkillSleightOfHand:
		return "Sleight of Hand"
	case SkillStealth:
		return "Stealth"
	case SkillArcana:
		return "Arcana"
	case SkillHistory:
		return "History"
	case SkillInvestigation:
		return "Investigation"
	case SkillNature:
		return "Nature"
	case SkillReligion:
		return "Religion"
	case SkillAnimalHandling:
		return "Animal Handling"
	case SkillInsight:
		return "Insight"
	case SkillMedicine:
		return "Medicine"
	case SkillPerception:
		return "Perception"
	case SkillSurvival:
		return "Survival"
	case SkillDeception:
		return "Deception"
	case SkillIntimidation:
		return "Intimidation"
	case SkillPerformance:
		return "Performance"
	case SkillPersuasion:
		return "Persuasion"
	default:
		return "Unknown"
	}
}

func (sk Skill) Stat() Stat {
	switch sk {
	case SkillAthletics:
		return Strength
	case SkillAcrobatics, SkillSleightOfHand, SkillStealth:
		return Dexterity
	case SkillArcana, SkillHistory, SkillInvestigation, SkillNature, SkillReligion:
		return Intelligence
	case SkillAnimalHandling, SkillInsight, SkillMedicine, SkillPerception, SkillSurvival:
		return Wisdom
	case SkillDeception, SkillIntimidation, SkillPerformance, SkillPersuasion:
		return Charisma
	default:
		return Strength
	}
}
