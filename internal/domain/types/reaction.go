package types

type ReactionTrigger string

const (
	TriggerAfterAttack ReactionTrigger = "after_attack"
	TriggerAfterDamage ReactionTrigger = "after_damage"
	TriggerAfterMove   ReactionTrigger = "after_move"
)
