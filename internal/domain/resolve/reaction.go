package resolve

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

func ResolveReactIntent(ctx Ctx, i intent.IntentReact) ([]events.Event, error) {
	reactor, ok := ctx.ReactorLookup(i.ReactorActorID)
	if !ok {
		return nil, fmt.Errorf("failed to lookup actor: %d", i.ReactorActorID)
	}
	attacker, ok := ctx.ReactorLookup(i.InitiatorActorID)
	if !ok {
		return nil, fmt.Errorf("failed to lookup actor: %d", i.InitiatorActorID)
	}
	rpos, ok := ctx.ActorPosLookup(i.ReactorActorID)
	if !ok {
		return nil, fmt.Errorf("failed to lookup reactor in the world: %d", i.ReactorActorID)
	}
	ipos, ok := ctx.ActorPosLookup(i.InitiatorActorID)
	if !ok {
		return nil, fmt.Errorf("failed to lookup reactor in the world: %d", i.InitiatorActorID)
	}

	hctx := hooks.ReactionCtx{
		Trigger:          i.Trigger,
		ReactorActorID:   i.ReactorActorID,
		InitiatorActorID: i.InitiatorActorID,
	}
	rctx := rules.ReactionCtx{
		Trigger:          i.Trigger,
		InitiatorPos:     ipos,
		InitiatorFromPos: i.InitiatorFromPos,
		ReactorPos:       rpos,
	}
	var evts []events.Event
	for _, h := range reactor.ReactionHooks() {
		res, err := h.React(&hctx)
		if err != nil {
			return nil, err
		}
		if res.Cancel {
			continue
		}
		if !rules.CanReact(attacker, reactor, rctx) {
			continue
		}
		if res.Negate {
			evts = append(evts, events.Negate{SourceActorID: reactor.ID(), Reason: res.NegateReason})
			evts = append(evts, events.TurnBudgetSpent{ActorID: reactor.ID(), Cost: types.CostReaction})
			return evts, nil
		}
		for _, ai := range res.AttackIntent {
			ai.Cost = types.CostReaction
			span, end := ctx.Sink.BeginSpan(NewReactedEvent(attacker.ID(), reactor.ID(), i.Trigger))
			ctx.Sink = span
			defer end(nil)

			revts, err := ResolveAttackIntent(ctx, ai)
			if err != nil {
				ctx.Sink.Emit(&trace.EventRaw{Name: "failed to resolve attack intent on reaction"})
				continue
			}
			evts = append(evts, revts...)
		}
	}
	if len(evts) > 1 {
		levts := make(map[string][]events.Event)
		for _, evt := range evts {
			levts[evt.EventKind()] = append(levts[evt.EventKind()], evt)
		}
		ctx.Sink.Emit(&trace.EventRaw{
			Name: "resolved reacted intent",
			Fields: map[string]any{
				"rctx":           rctx,
				"rules.CanReact": rules.CanReact(attacker, reactor, rctx),
				"evts":           levts,
			},
		})
	}
	return evts, nil

}
