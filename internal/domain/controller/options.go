package controller

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/utils"
)

// Options lists everything the turn's actor can do: move, attack, cast,
// activate, end the turn, and equip or unequip an item. Each is marked with
// the reason it can't be chosen right now, if any, and numbered with its
// OptionID. Nothing is hidden: a player sees what they have and why it isn't
// usable.
func Options(turn TurnCtx) []types.ControllerOption {
	actor := turnActor(turn)
	if actor == nil {
		return nil
	}
	opts := defaultOptions(actor)
	for _, a := range hooks.Of[hooks.Activatable](actor.Hooks()) {
		spec := a.ActivationSpec(actor)
		opt := types.ControllerOption{
			Kind:        types.OptionActivate,
			FeatureID:   a.ID(),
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
	opts = append(opts, types.ControllerOption{
		Kind:        types.OptionEndTurn,
		Name:        "End turn",
		Description: "End turn",
		Cost:        types.CostFree,
	})
	opts = append(opts, equipmentOptions(actor)...)
	for i := range opts {
		opts[i].ID = types.OptionID(i + 1)
	}
	return opts
}

// ReactionOptions lists the turn's actor's reactions to ev, numbered with
// their OptionIDs. A reaction whose trigger doesn't match ev for this actor is
// left out; the rest are marked with the reason they can't be used, if any. A
// reaction spell is listed once per prepared entry of it, each naming its
// class. It returns nil when ev opens no window for the actor.
func ReactionOptions(turn TurnCtx, ev events.Event) []types.ControllerOption {
	actor := turnActor(turn)
	if actor == nil {
		return nil
	}
	rctx, ok := hooks.NewReactionCtx(ev, actor.ID(), stateLookup{turn.State})
	if !ok {
		return nil
	}
	rctx.Reactor = actor
	var opts []types.ControllerOption
	for _, h := range hooks.Of[hooks.Reaction](actor.Hooks()) {
		for _, spec := range h.ReactionSpecs(rctx) {
			triggered, err := rules.ReactionEligibility(actor, h, spec, rctx)
			if !triggered {
				continue
			}
			opt := types.ControllerOption{
				Kind:        types.OptionReact,
				FeatureID:   h.ID(),
				Cost:        types.CostReaction,
				Name:        spec.Name,
				Description: spec.Description,
				Spell:       spec.Spell,
			}
			if err != nil {
				opt.Unavailable = err.Error()
			}
			if spec.Spell == "" {
				opts = append(opts, opt)
				continue
			}
			for _, e := range actor.PreparedSpellEntries() {
				if e.SpellKey == spec.Spell {
					opt.Class = e.ClassKey
					opts = append(opts, opt)
				}
			}
		}
	}
	for i := range opts {
		opts[i].ID = types.OptionID(i + 1)
	}
	return opts
}

// FirstAvailable returns the first option that can be chosen.
func FirstAvailable(opts []types.ControllerOption) (types.ControllerOption, bool) {
	for _, o := range opts {
		if o.Available() {
			return o, true
		}
	}
	return types.ControllerOption{}, false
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

func defaultOptions(a *state.Actor) []types.ControllerOption {
	var opts []types.ControllerOption
	mo := types.ControllerOption{
		Kind:        types.OptionMove,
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

	ao := types.ControllerOption{
		Kind:        types.OptionAttack,
		Action:      types.ActionAttack,
		Name:        "Attack",
		Description: "Attack",
		Cost:        types.CostAction,
		Unavailable: "",
	}
	if _, ok := rules.ActionCover(a, types.ActionAttack); ok {
		ao.Cost = types.CostFree
	} else if ua := rules.PayError(a, types.CostAction); ua != nil {
		ao.Unavailable = ua.Error()
	}
	opts = append(opts, ao)
	for _, s := range a.PreparedSpellEntries() {
		if spec, ok := registry.GlobalRegistry.Spells.Get(s.SpellKey); ok {
			if spec.Cost == types.CostReaction {
				continue
			}
			so := types.ControllerOption{
				Kind:        types.OptionCast,
				Action:      types.ActionCast,
				Name:        spec.Name,
				Description: spec.Description,
				Cost:        spec.Cost,
				Spell:       s.SpellKey,
				Class:       s.ClassKey,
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

// equipmentOptions lists an unequip option for each item a is wearing or
// wielding, and an equip option for each other equipable item it carries.
func equipmentOptions(a *state.Actor) []types.ControllerOption {
	var opts []types.ControllerOption
	eq := a.Equipment()
	for _, p := range a.Inventory() {
		if p == nil {
			continue
		}
		item := *p
		if _, ok := item.(items.Equipable); !ok {
			continue
		}
		opt := types.ControllerOption{
			Kind:        types.OptionEquip,
			Item:        item.ID(),
			Name:        item.Name(),
			Description: "Equip " + item.Name(),
			Cost:        types.CostFree,
		}
		if equipped(eq, item.ID()) {
			opt.Kind = types.OptionUnequip
			opt.Description = "Unequip " + item.Name()
		}
		opts = append(opts, opt)
	}
	return opts
}

func equipped(eq types.ActorEquipment, id types.ItemInstanceID) bool {
	for _, slot := range []*types.ItemInstanceID{eq.Weapon, eq.Armor, eq.Shield} {
		if slot != nil && *slot == id {
			return true
		}
	}
	return false
}
