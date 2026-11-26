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
		err := fmt.Errorf("failed to lookup reactor: %d", i.ReactorActorID)
		ctx.Sink.Emit(trace.ErrorEvent("failed to lookup actor", err))
		return nil, err
	}
	initiator, ok := ctx.ReactorLookup(i.InitiatorActorID)
	if !ok {
		err := fmt.Errorf("failed to lookup initiator: %d", i.InitiatorActorID)
		ctx.Sink.Emit(trace.ErrorEvent("failed to lookup actor", err))
		return nil, err
	}
	rpos, ok := ctx.World.PosOf(i.ReactorActorID)
	if !ok {
		err := fmt.Errorf("failed to lookup reactor in the world: %d", i.ReactorActorID)
		ctx.Sink.Emit(trace.ErrorEvent("failed to lookup reactor in world", err))
		return nil, err
	}
	ipos, ok := ctx.World.PosOf(i.InitiatorActorID)
	if !ok {
		err := fmt.Errorf("failed to lookup initiator in the world: %d", i.InitiatorActorID)
		ctx.Sink.Emit(trace.ErrorEvent("failed to lookup initiator in world", err))
		return nil, err
	}

	h, err := findReaction(reactor, i.FeatureInstanceID)
	if err != nil {
		ctx.Sink.Emit(trace.ErrorEvent("failed to find reaction", err))
		return nil, err
	}
	if spec := h.ReactionSpec(); spec.Trigger != i.Trigger {
		return nil, fmt.Errorf("cannot react: %s reacts to %v, not %v", spec.Name, spec.Trigger, i.Trigger)
	}
	if !rules.HasReaction(reactor) {
		return nil, fmt.Errorf("cannot react: no reaction available")
	}
	hctx := hooks.ReactionCtx{
		Trigger:          i.Trigger,
		ReactorActorID:   i.ReactorActorID,
		InitiatorActorID: i.InitiatorActorID,
		Initiator:        initiator,
		ReactorPos:       rpos,
		InitiatorPos:     ipos,
		InitiatorFromPos: i.InitiatorFromPos,
	}
	if err := h.CanReact(&hctx); err != nil {
		return nil, fmt.Errorf("cannot react: %w", err)
	}

	res, err := h.React(&hctx)
	if err != nil {
		ctx.Sink.Emit(trace.ErrorEvent("failed to react", err))
		return nil, err
	}
	if res.Cancel {
		ctx.Sink.Emit(&trace.EventRaw{Name: "reaction returned cancel"})
		return nil, nil
	}
	if res.Negate {
		return []events.Event{
			events.Negate{SourceActorID: reactor.ID(), Reason: res.NegateReason},
			events.TurnBudgetSpent{ActorID: reactor.ID(), Cost: types.CostReaction},
		}, nil
	}
	var evts []events.Event
	for _, ai := range res.AttackIntent {
		ai.Cost = types.CostReaction
		revts, err := resolveReactionAttack(ctx, initiator.ID(), reactor.ID(), i.Trigger, ai)
		if err != nil {
			ctx.Sink.Emit(trace.ErrorEvent("failed to resolve attack intent on reaction", err))
			continue
		}
		evts = append(evts, revts...)
	}
	return evts, nil
}

// resolveReactionAttack resolves one attack from a reaction inside its own
// span.
func resolveReactionAttack(ctx Ctx, initiatorID, reactorID types.ActorID, trigger types.ReactionTrigger, ai intent.IntentAttack) ([]events.Event, error) {
	span, end := ctx.Sink.BeginSpan(NewReactedEvent(initiatorID, reactorID, trigger))
	ctx.Sink = span
	defer end(nil)
	return ResolveAttackIntent(ctx, ai)
}

func findReaction(reactor Reactor, id types.FeatureInstanceID) (hooks.Reaction, error) {
	for _, h := range hooks.Of[hooks.Reaction](reactor.Hooks()) {
		if h.ID() == id {
			return h, nil
		}
	}
	return nil, fmt.Errorf("reaction %d not found on actor %d", id, reactor.ID())
}
