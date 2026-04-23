package resolve

import (
	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func newRollContext(rollType types.RollType, rng roll.Rng, reroll func(string) bool, actors ...Roller) *roll.Context {
	if reroll == nil {
		reroll = func(string) bool { return true }
	}
	ctx := roll.NewContext(rollType, rng, reroll)
	if len(actors) == 0 {
		return ctx
	}
	ctx.RollerID = actors[0].ID()
	for _, a := range actors {
		for _, h := range a.BeforeRollHooks() {
			ctx.BeforeHooks = append(ctx.BeforeHooks, h.BeforeRoll)
		}
		for _, h := range a.ModifyRollHooks() {
			ctx.ModifyHooks = append(ctx.ModifyHooks, h.ModifyRoll)
		}
		for _, h := range a.AfterRollHooks() {
			ctx.AfterHooks = append(ctx.AfterHooks, h.AfterRoll)
		}
	}
	return ctx
}
