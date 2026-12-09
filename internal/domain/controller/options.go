package controller

import (
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/utils"
)

// ActionOptions lists every activatable the turn's actor has, each marked
// with the reason it can't be activated right now, if any. Nothing is hidden:
// a player sees what they have and why it isn't usable.
func ActionOptions(turn TurnCtx) []types.ActionOption {
	actor := turnActor(turn)
	if actor == nil {
		return nil
	}
	opts := defaultOptions(actor)
	for _, a := range hooks.Of[hooks.Activatable](actor.Hooks()) {
		spec := a.ActivationSpec(actor)
		opt := types.ActionOption{
			ID:          a.ID(),
			Action:      types.ActionActivate,
			Name:        spec.Name,
			Description: spec.Description,
			Cost:        spec.Cost,
		}
		if err := rules.ActivationEligibility(actor, a); err != nil {
			opt.Unavailable = err.Error()
		}
		opts = append(opts, opt)
	}
	return opts
}

// ReactionOptions lists the turn's actor's reactions to ev. A reaction whose
// trigger doesn't match ev for this actor is left out; the rest are marked
// with the reason they can't be used, if any. It returns nil when ev opens no
// window for the actor.
func ReactionOptions(turn TurnCtx, ev events.Event) []types.ActionOption {
	actor := turnActor(turn)
	if actor == nil {
		return nil
	}
	rctx, ok := hooks.NewReactionCtx(ev, actor.ID(), stateLookup{turn.State})
	if !ok {
		return nil
	}
	rctx.Reactor = actor
	var opts []types.ActionOption
	for _, h := range hooks.Of[hooks.Reaction](actor.Hooks()) {
		for _, spec := range h.ReactionSpecs(rctx) {
			triggered, err := rules.ReactionEligibility(actor, h, spec, rctx)
			if !triggered {
				continue
			}
			opt := types.ActionOption{
				ID:          h.ID(),
				Cost:        types.CostReaction,
				Name:        spec.Name,
				Description: spec.Description,
				Spell:       spec.Spell,
			}
			if err != nil {
				opt.Unavailable = err.Error()
			}
			if spec.Spell != "" {
				opt.Classes = preparedBy(actor, spec.Spell)
			}
			opts = append(opts, opt)
		}
	}
	return opts
}

// preparedBy lists, sorted, the classes in which actor has spell prepared.
func preparedBy(actor *state.Actor, spell types.SpellKey) []types.ClassKey {
	var classes []types.ClassKey
	for _, e := range actor.PreparedSpellEntries() {
		if e.SpellKey == spell {
			classes = append(classes, e.ClassKey)
		}
	}
	slices.Sort(classes)
	return slices.Compact(classes)
}

// FirstAvailable returns the first option that can be chosen.
func FirstAvailable(opts []types.ActionOption) (types.ActionOption, bool) {
	for _, o := range opts {
		if o.Available() {
			return o, true
		}
	}
	return types.ActionOption{}, false
}

func turnActor(turn TurnCtx) *state.Actor {
	if turn.State == nil {
		return nil
	}
	return turn.State.Actors[turn.ActorID]
}

// stateLookup adapts a State to hooks.ReactionLookup.
type stateLookup struct{ s *state.State }

func (l stateLookup) Actor(id types.ActorID) (hooks.ReactionActor, bool) {
	a, ok := l.s.Actors[id]
	if !ok || a == nil {
		return nil, false
	}
	return a, true
}

func (l stateLookup) PosOf(id types.ActorID) (types.Pos, bool) {
	if l.s.Area == nil {
		return types.Pos{}, false
	}
	p, ok := l.s.Area.ActorPos[id]
	return p, ok
}

func defaultOptions(a *state.Actor) []types.ActionOption {
	var opts []types.ActionOption
	mo := types.ActionOption{
		Action:      types.ActionMove,
		Name:        "Move",
		Description: "Move",
		Cost:        types.CostMovement,
		Unavailable: "out of movement",
	}
	if rules.HasMovement(a) {
		mo.Unavailable = ""
	}
	opts = append(opts, mo)

	ao := types.ActionOption{
		Action:      types.ActionAttack,
		Name:        "Attack",
		Description: "Attack",
		Cost:        types.CostAction,
		Unavailable: "",
	}
	ua := rules.PayError(a, types.CostAction)
	if ua != nil {
		ao.Unavailable = ua.Error()
	}
	opts = append(opts, ao)
	for _, s := range a.PreparedSpellEntries() {
		if spec, ok := registry.GlobalRegistry.Spells.Get(s.SpellKey); ok {
			if spec.Cost == types.CostReaction {
				continue
			}
			so := types.ActionOption{
				Action:      types.ActionCast,
				Name:        spec.Name,
				Description: spec.Description,
				Cost:        spec.Cost,
				Spell:       s.SpellKey,
				Classes:     []types.ClassKey{s.ClassKey},
				Unavailable: "",
			}
			ua := utils.WrapError(rules.SpellSlotError(a, s.SpellKey), rules.PayError(a, spec.Cost))
			if ua != nil {
				so.Unavailable = ua.Error()
			}
			opts = append(opts, so)
		}
	}
	return opts

}
