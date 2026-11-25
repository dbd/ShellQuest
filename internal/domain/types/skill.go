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
	return string(sk)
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
