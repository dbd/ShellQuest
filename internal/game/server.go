package game

import (
	"fmt"
	"sync"

	"github.com/dbd/ShellQuest/internal/adapters/save"
	"github.com/dbd/ShellQuest/internal/domain/controller"
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/savedata"
	"github.com/dbd/ShellQuest/internal/trace"
)

type Server struct {
	game         *Game
	cmds         <-chan Command
	events       chan<- ServerEvent
	playerInputs map[types.ActorID]chan intent.Intent

	mu   sync.RWMutex
	snap Snapshot
}

type ServerCtx struct {
	Cancel       bool
	CancelReason string
}

func (s *Server) sendReroll(actorID types.ActorID, reason string) bool {
	s.events <- EventReroll{Trigger: reason, EventSnapshot: EventSnapshot{Snapshot: s.snap}}
	i := <-s.playerInputs[actorID]
	if rr, ok := i.(intent.IntentReroll); ok {
		return rr.Accepted
	}
	s.game.sink.Emit(trace.ErrorEvent("pulled the wrong event off the intent channel!", nil))
	return false
}

func NewServer(g *Game, cmds <-chan Command, evs chan<- ServerEvent) *Server {
	s := &Server{game: g, cmds: cmds, events: evs, playerInputs: make(map[types.ActorID]chan intent.Intent)}
	for actorID, ctrl := range g.controllers {
		if pc, ok := ctrl.(*controller.PlayerController); ok {
			ch := make(chan intent.Intent)
			s.playerInputs[actorID] = ch
			id := actorID
			pc.RerollFunc = func(reason string) bool { return s.sendReroll(id, reason) }
		}
	}
	return s
}

func (s *Server) Run(ctx ServerCtx) error {
	s.snapshot()
	go s.eventLoop()
	for {
		if ctx.Cancel {
			if ctx.CancelReason != "" {
				return fmt.Errorf("%s", ctx.CancelReason)
			}
			return nil
		}
		switch s.game.mode {
		case CombatMode:
			if err := s.runCombatTurn(ctx); err != nil {
				return err
			}
		case ExplorationMode:
			if err := s.runExplorationTurn(ctx); err != nil {
				return err
			}
		}
		for actorID, ctrl := range s.game.controllers {
			if pc, ok := ctrl.(*controller.PlayerController); ok && pc.RerollFunc == nil {
				if _, exists := s.playerInputs[actorID]; !exists {
					s.playerInputs[actorID] = make(chan intent.Intent)
				}
				id := actorID
				pc.RerollFunc = func(reason string) bool { return s.sendReroll(id, reason) }
			}
		}
		s.game.checkTransition()
		s.snapshot()
		s.events <- EventSnapshot{Snapshot: s.snap}
	}
}

func (s *Server) processEvents(evts []events.Event) error {
	stack := evts
	for len(stack) > 0 {
		ev := stack[0]
		stack = stack[1:]
		s.game.Apply([]events.Event{ev})
		if rctx := reactionCtxFor(ev); rctx != nil {
			reactions, err := s.collectReactions(rctx)
			if err != nil {
				return err
			}
			stack = append(reactions, stack...)
		}
	}
	return nil
}

func reactionCtxFor(ev events.Event) *hooks.ReactionCtx {
	switch e := ev.(type) {
	case events.Attack:
		return &hooks.ReactionCtx{Trigger: types.TriggerAfterAttack, InitiatorActorID: e.AttackerID, ReactorActorID: e.DefenderID}
	case events.DealDamage:
		return &hooks.ReactionCtx{Trigger: types.TriggerAfterDamage, InitiatorActorID: e.AttackerID, ReactorActorID: e.DefenderID}
	case events.Move:
		return &hooks.ReactionCtx{Trigger: types.TriggerAfterMove, InitiatorActorID: e.TargetActorID, InitiatorFromPos: e.FromPos}
	}
	return nil
}

func (s *Server) collectReactions(rctx *hooks.ReactionCtx) ([]events.Event, error) {
	var result []events.Event
	order := s.game.combat.order
	if s.game.mode == ExplorationMode {
		order = s.game.exploration.order
	}
	for _, actorID := range order {
		if rctx.InitiatorActorID == actorID {
			continue
		}
		actor, ok := s.game.state.Actors[actorID]
		if !ok {
			continue
		}
		rpos, ok := s.game.state.World.ActorPos[actorID]
		if !ok {
			continue
		}
		ipos, ok := s.game.state.World.ActorPos[rctx.InitiatorActorID]
		if !ok {
			continue
		}
		attacker, ok := s.game.state.Actors[rctx.InitiatorActorID]
		if !ok {
			continue
		}
		var available []ReactionOption
		for _, h := range actor.ReactionHooks() {
			spec := h.ReactionSpec()
			if spec.Trigger != rctx.Trigger {
				continue
			}
			if !rules.CanReact(attacker, actor, rules.ReactionCtx{
				Trigger:          rctx.Trigger,
				InitiatorPos:     ipos,
				InitiatorFromPos: rctx.InitiatorFromPos,
				ReactorPos:       rpos,
			}) {
				continue
			}
			available = append(available, ReactionOption{
				FeatureInstanceID: spec.FeatureInstanceID,
				Name:              spec.Name,
				Desc:              spec.Description,
			})
		}
		if len(available) == 0 {
			continue
		}
		ctrl := s.game.controllers[actorID]
		if ctrl == nil {
			continue
		}
		tctx := s.game.turnCtxs[actorID]

		if ctrl.IsPlayer() {
			s.snapshot()
			s.game.sink.Emit(&trace.EventRaw{
				Name: "sending event reaction",
				Fields: map[string]any{
					"InitiatorActorID": rctx.InitiatorActorID,
					"CurrentActorID":   s.game.CurrentActor(),
					"OrderActorID":     actorID,
				},
			})
			s.events <- EventReaction{EventSnapshot: EventSnapshot{Snapshot: s.snap}, ReactionOptions: available, Trigger: rctx.Trigger}
		}

		var ri intent.Intent
		cctx := controller.ControllerCtx{
			Sink:       s.game.sink,
			Emit:       func(i intent.Intent) { ri = i },
			Done:       func() {},
			NextIntent: func() intent.Intent { return <-s.playerInputs[actorID] },
		}
		if err := ctrl.React(cctx, tctx, *rctx); err != nil {
			continue
		}
		if ri != nil {
			s.game.sink.Emit(&trace.EventRaw{Name: fmt.Sprintf("%d reacted: %s", actorID, ri.Name())})
		}

		if ctrl.IsPlayer() {
			i, ok := ri.(intent.IntentReact)
			if !ok || i.FeatureInstanceID == types.InvalidFeatureInstanceID {
				continue
			}
			i.InitiatorActorID = rctx.InitiatorActorID
			ri = i
		}

		if ri == nil {
			continue
		}
		evts, err := s.game.Route(ri)
		s.game.sink.Emit(&trace.EventRaw{
			Name: fmt.Sprintf("%d reacted: %s", actorID, ri.Name()),
			Fields: map[string]any{
				"events": evts,
				"err":    err,
			},
		})
		if err != nil {
			continue
		}
		result = append(result, evts...)
	}
	return result, nil
}

func (s *Server) runCombatTurn(ctx ServerCtx) error {
	actor := s.game.CurrentActor()
	ctrl := s.game.controllers[actor]
	if ctrl == nil {
		return fmt.Errorf("no controller for actor %+v", actor)
	}

	for {
		tctx := s.game.turnCtxs[actor]
		var emitted intent.Intent
		cctx := controller.ControllerCtx{
			Sink:       s.game.sink,
			Emit:       func(i intent.Intent) { emitted = i },
			Done:       func() {},
			NextIntent: func() intent.Intent { return <-s.playerInputs[actor] },
		}
		if err := ctrl.Act(cctx, tctx); err != nil {
			return err
		}
		s.game.sink.Emit(&trace.EventRaw{
			Lvl:    trace.Debug,
			Name:   "controller intent",
			Fields: map[string]any{"i": emitted},
		})
		evts, err := s.game.Route(emitted)
		if err != nil {
			s.game.sink.Emit(NewRouteError(err))
		}
		if err := s.processEvents(evts); err != nil {
			s.game.sink.Emit(trace.ErrorEvent("failed to processEvents", err))
			return err
		}
		for _, e := range evts {
			switch ev := e.(type) {
			case events.TurnEnded:
				return s.game.AdvanceTurn()
			case events.Targeted:
				tctx := s.game.turnCtxs[ev.TargetActorID]
				tctx.LastTargeterID = ev.SourceActorID
				s.game.turnCtxs[ev.TargetActorID] = tctx
			}
		}
		s.snapshot()
		s.events <- EventSnapshot{Snapshot: s.snap}
	}
}

func (s *Server) runExplorationTurn(ctx ServerCtx) error {
	actor := s.game.CurrentActor()
	ctrl := s.game.controllers[actor]
	if ctrl == nil {
		return fmt.Errorf("no controller for actor %+v", actor)
	}

	for {
		tctx := s.game.turnCtxs[actor]
		var emitted intent.Intent
		cctx := controller.ControllerCtx{
			Sink:       s.game.sink,
			Emit:       func(i intent.Intent) { emitted = i },
			Done:       func() {},
			NextIntent: func() intent.Intent { return <-s.playerInputs[actor] },
		}
		if err := ctrl.Act(cctx, tctx); err != nil {
			return err
		}
		s.game.sink.Emit(&trace.EventRaw{
			Lvl:    trace.Debug,
			Name:   "controller intent",
			Fields: map[string]any{"i": emitted},
		})
		evts, err := s.game.Route(emitted)
		if err != nil {
			s.game.sink.Emit(NewRouteError(err))
		}
		if err := s.processEvents(evts); err != nil {
			s.game.sink.Emit(trace.ErrorEvent("failed to processEvents", err))
			return err
		}
		for _, e := range evts {
			switch ev := e.(type) {
			case events.TurnEnded:
				return s.game.AdvanceTurn()
			case events.Targeted:
				tctx := s.game.turnCtxs[ev.TargetActorID]
				tctx.LastTargeterID = ev.SourceActorID
				s.game.turnCtxs[ev.TargetActorID] = tctx
			case events.Attack:
				s.game.EndExploration()
				s.game.StartCombat(s.game.allCombatants())
			}
		}
		s.snapshot()
		s.events <- EventSnapshot{Snapshot: s.snap}
	}
}

func (s *Server) snapshot() {
	snap := s.game.Snapshot()
	s.mu.Lock()
	s.snap = snap
	s.mu.Unlock()
}

func (s *Server) eventLoop() {
	for cmd := range s.cmds {
		switch c := cmd.(type) {
		case CommandIntent:
			if ch, ok := s.playerInputs[c.ActorID]; ok {
				ch <- c.Intent
			} else {
				s.game.sink.Emit(trace.ErrorEvent("no player input channel for actor", nil))
			}
		case CommandJoin:
			s.game.sink.Emit(&trace.EventRaw{
				Lvl:  trace.Debug,
				Name: "Received join",
			})
			s.events <- EventSnapshot{Snapshot: s.snap}
		case CommandSave:
			s.game.sink.Emit(&trace.EventRaw{
				Lvl:  trace.Debug,
				Name: fmt.Sprintf("Saving to %s", c.Path),
			})
			a, fi, ci, sp, ii, ar := types.CurrentIDCounters()
			gameParams := make(map[string]any)
			for k, p := range s.game.ToParams() {
				gameParams[k] = p.Get()
			}
			counters := savedata.IDCounters{Actor: a, FeatureInstance: fi, ClassInstance: ci, Spell: sp, ItemInstance: ii, Area: ar}
			if err := save.SaveState(s.game.state.Actors, s.game.state.World, gameParams, counters, c.Path); err != nil {
				s.game.sink.Emit(trace.ErrorEvent("failed to save game", err))
			}
		}
	}
	s.game.sink.Emit(&trace.EventRaw{
		Lvl:  trace.Debug,
		Scp:  "Server.eventLoop",
		Name: "done?",
	})
}

func (s *Server) newEndTurnIntent(actorID types.ActorID) intent.IntentEndTurn {
	i := intent.IntentEndTurn{TargetActorID: actorID}
	actor, ok := s.game.state.Actors[actorID]
	if !ok {
		return i
	}
	i.Attacked = actor.TurnBudget().AttacksUsed > 0
	i.Moved = actor.TurnBudget().MovementUsed > types.DistanceTiles(0)
	i.Targeted = s.game.turnCtxs[actorID].LastTargeterID != types.InvalidActorID
	return i
}
