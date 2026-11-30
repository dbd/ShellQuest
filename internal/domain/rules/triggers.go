package rules

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// Triggered reports whether rctx's event matches trigger for its reactor. It
// is side-effect-free. Each trigger is checked by its own function; an unknown
// trigger never matches.
func Triggered(trigger types.ReactionTrigger, rctx *hooks.ReactionCtx) bool {
	switch trigger {
	case types.TriggerLeavesReach:
		return leavesReach(rctx)
	case types.TriggerHitByAttack:
		return hitByAttack(rctx)
	case types.TriggerTookDamage:
		return tookDamage(rctx)
	}
	return false
}

// leavesReach: the mover was within the reactor's reach before the move and
// isn't after it. A disengaged mover doesn't provoke.
func leavesReach(rctx *hooks.ReactionCtx) bool {
	if _, ok := rctx.Event.(events.Move); !ok {
		return false
	}
	if rctx.Initiator == nil || rctx.Initiator.HasEffect(types.EffectDisengaged) {
		return false
	}
	return rctx.InitiatorFromPos.IsAdjacent8(rctx.ReactorPos) && !rctx.InitiatorPos.IsAdjacent8(rctx.ReactorPos)
}

// hitByAttack: the reactor is the defender of an attack whose roll hit. The
// roller decided the hit against the reactor's AC when it rolled.
func hitByAttack(rctx *hooks.ReactionCtx) bool {
	e, ok := rctx.Event.(events.Attack)
	return ok && e.DefenderID == rctx.ReactorActorID && rctx.Roll.Success
}

// tookDamage: the reactor is the target of damage from another creature.
func tookDamage(rctx *hooks.ReactionCtx) bool {
	e, ok := rctx.Event.(events.DealDamage)
	return ok && e.DefenderID == rctx.ReactorActorID
}
