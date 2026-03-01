package hooks

import (
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
)

// Constructor functions

func NewActionCtx(a types.ActorIdentity, actionType types.ActionType) *ActionCtx {
	return &ActionCtx{
		Actor: a,
		Type:  actionType,
		Tags:  make(types.Tags),
	}
}

func NewAttackCtx(attacker types.AttackerProgressor, defender types.Defender, rng rand.RNG) *AttackCtx {
	return &AttackCtx{
		Attacker: attacker,
		Defender: defender,
		Tags:     make(types.Tags),
		Rng:      rng,
		Data:     make(map[string]interface{}),
	}
}

func NewDamageCtx(attacker types.AttackerProgressor, defender types.Defender, baseDamage int, rng rand.RNG) *DamageCtx {
	return &DamageCtx{
		Attacker:   attacker,
		Defender:   defender,
		Tags:       make(types.Tags),
		Rng:        rng,
		BaseDamage: baseDamage,
		Damage:     baseDamage,
		Data:       make(map[string]interface{}),
	}
}

func NewDamageCtxFromAttack(attackCtx *AttackCtx, baseDamage int) *DamageCtx {
	ctx := NewDamageCtx(attackCtx.Attacker, attackCtx.Defender, baseDamage, attackCtx.Rng)
	ctx.Advantage = attackCtx.Advantage
	ctx.Disadvantage = attackCtx.Disadvantage
	ctx.Natural20 = attackCtx.Natural20
	ctx.Tags = attackCtx.Tags
	for k, v := range attackCtx.Data {
		ctx.Data[k] = v
	}
	return ctx
}

func NewTurnCtx(a TurnActor, turn int) *TurnCtx {
	// Calculate movement in tiles from BaseMove (feet)
	// Standard: 30 feet = 6 tiles (5 feet per tile)
	return &TurnCtx{
		Actor:              a,
		Turn:               turn,
		MovePoints:         types.ToTiles(a.BaseMove()), // Movement distance in tiles
		ActionPoints:       1,
		AttackActionPoints: 0,
		BonusActionPoints:  1,
		CanAct:             true,
		CanReact:           true,
		CanMove:            true,
	}
}

func NewRestCtx(a types.ActorIdentity, longRest bool) *RestCtx {
	return &RestCtx{
		Actor:    a,
		LongRest: longRest,
	}
}

func NewKillCtx(killer, victim types.ActorIdentity) *KillCtx {
	return &KillCtx{
		Killer: killer,
		Victim: victim,
	}
}

// FromCommand builds an ActionCtx from a game command
// This centralizes the command -> context conversion logic
func FromCommand(a types.ActorIdentity, cmd interface{}) *ActionCtx {
	// This is a placeholder - actual implementation depends on Command structure
	// For now, return basic context
	actx := NewActionCtx(a, types.ActionMove) // Will be overridden

	// Type assertion to get command details
	// In real implementation, cmd would be a concrete type with Type, Target, TargetPos fields

	return actx
}
