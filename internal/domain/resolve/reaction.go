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
// available is rejected. It spends the reaction, so the work the reaction
// schedules, such as an Opportunity Attack's attack, is returned in Next
// already paid for.
func ResolveReactIntent(ctx Ctx, i intent.IntentReact) (Result, error) {
	reactor, ok := ctx.ReactorLookup(i.ReactorActorID)
	if !ok {
		err := fmt.Errorf("failed to lookup reactor: %d", i.ReactorActorID)
		ctx.Sink.Emit(trace.ErrorEvent("failed to lookup actor", err))
		return Result{}, err
	}
	h, err := findReaction(reactor, i.FeatureInstanceID)
	if err != nil {
		ctx.Sink.Emit(trace.ErrorEvent("failed to find reaction", err))
		return Result{}, err
	}
	hctx, ok := hooks.NewReactionCtx(i.Event, i.ReactorActorID, reactionLookup{ctx})
	if !ok {
		return Result{}, fmt.Errorf("cannot react: %v opens no reaction window for actor %d", i.Event, i.ReactorActorID)
	}
	hctx.Reactor = reactor
	hctx.SpellKey = i.SpellKey
	hctx.ClassKey = i.ClassKey
	hctx.SlotLevel = i.SlotLevel
	var spec hooks.ReactionSpec
	found := false
	for _, candidate := range h.ReactionSpecs(hctx) {
		if candidate.Spell == i.SpellKey {
			spec = candidate
			found = true
			break
		}
	}
	if !found {
		return Result{}, fmt.Errorf("cannot react: selected choice is unavailable")
	}
	triggered, err := rules.ReactionEligibility(reactor, h, spec, hctx)
	if !triggered {
		return Result{}, fmt.Errorf("cannot react: %s doesn't answer this event", spec.Name)
	}
	if err != nil {
		return Result{}, fmt.Errorf("cannot react: %w", err)
	}

	if spec.Spell != "" {
		if err := rules.ValidateReactionSpellChoice(reactor, spec.Spell, i.ClassKey, i.SlotLevel); err != nil {
			return Result{}, fmt.Errorf("cannot react: %w", err)
		}
	} else if i.ClassKey != "" || i.SlotLevel != 0 {
		return Result{}, fmt.Errorf("cannot react: non-spell reaction has spell parameters")
	}
	res, err := h.React(hctx)
	if err != nil {
		ctx.Sink.Emit(trace.ErrorEvent("failed to react", err))
		return Result{}, err
	}
	if res.Cancel {
		ctx.Sink.Emit(&trace.EventRaw{Name: "reaction returned cancel"})
		return Result{}, nil
	}
	ctx.Sink.Emit(NewReactedEvent(hctx.InitiatorActorID, reactor.ID(), spec.Trigger))
	spent := events.TurnBudgetSpent{ActorID: reactor.ID(), Cost: types.CostReaction}
	return Result{Events: []events.Event{spent}, Next: res.Next}, nil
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
