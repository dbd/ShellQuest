package effects

import (
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/rules"
)

// ownerIncapacitated reports whether the observed event killed the owner or
// left it Incapacitated, and why. Every effect in rules.ActionBlockingEffects
// includes the Incapacitated condition. An applied effect isn't proof the
// owner has it, so it is confirmed on the owner.
func ownerIncapacitated(ctx *hooks.EventCtx) (string, bool) {
	owner := ctx.Owner.ID()
	switch ev := ctx.Event.(type) {
	case events.ActorDied:
		if ev.ActorID == owner {
			return "died", true
		}
	case events.ApplyEffect:
		if ev.TargetID == owner && slices.Contains(rules.ActionBlockingEffects, ev.EffectType) && ctx.Owner.HasEffect(ev.EffectType) {
			return "incapacitated", true
		}
	}
	return "", false
}
