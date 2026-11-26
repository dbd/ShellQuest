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

// ResolveReactIntent runs the reaction the reactor selected for the event on
// the intent. It rebuilds the reactor's view of the event and runs the same
// eligibility check the options are listed with, so a reaction that wasn't
// available is rejected.
func ResolveReactIntent(ctx Ctx, i intent.IntentReact) ([]events.Event, error) {
	reactor, ok := ctx.ReactorLookup(i.ReactorActorID)
	if !ok {
		err := fmt.Errorf("failed to lookup reactor: %d", i.ReactorActorID)
		ctx.Sink.Emit(trace.ErrorEvent("failed to lookup actor", err))
		return nil, err
	}
	h, err := findReaction(reactor, i.FeatureInstanceID)
	if err != nil {
		ctx.Sink.Emit(trace.ErrorEvent("failed to find reaction", err))
		return nil, err
	}
	hctx, ok := hooks.NewReactionCtx(i.Event, i.ReactorActorID, reactionLookup{ctx})
	if !ok {
		return nil, fmt.Errorf("cannot react: %v opens no reaction window for actor %d", i.Event, i.ReactorActorID)
	}
	spec := h.ReactionSpec()
	triggered, err := rules.ReactionEligibility(reactor, h, hctx)
	if !triggered {
		return nil, fmt.Errorf("cannot react: %s doesn't answer this event", spec.Name)
	}
	if err != nil {
		return nil, fmt.Errorf("cannot react: %w", err)
	}

	res, err := h.React(hctx)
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
		revts, err := resolveReactionAttack(ctx, hctx.InitiatorActorID, reactor.ID(), spec.Trigger, ai)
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

// reactionLookup adapts Ctx to hooks.ReactionLookup.
type reactionLookup struct{ ctx Ctx }

func (l reactionLookup) Actor(id types.ActorID) (hooks.ReactionActor, bool) {
	a, ok := l.ctx.ReactorLookup(id)
	if !ok {
		return nil, false
	}
	return a, true
}

func (l reactionLookup) PosOf(id types.ActorID) (types.Pos, bool) {
	return l.ctx.World.PosOf(id)
}
