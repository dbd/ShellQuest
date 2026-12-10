package game

import (
	"fmt"
	"sync"

	"github.com/dbd/ShellQuest/internal/adapters/save"
	"github.com/dbd/ShellQuest/internal/domain/controller"
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/savedata"
	"github.com/dbd/ShellQuest/internal/trace"
)

type Server struct {
	game          *Game
	cmds          <-chan Command
	events        chan<- ServerEvent
	playerInputs  map[types.ActorID]chan intent.Intent
	playerChoices map[types.ActorID]chan types.Choice
	saveReqs      chan CommandSave

	mu   sync.RWMutex
	snap Snapshot
}

// saveQueueSize bounds pending save requests. eventLoop must never block on
// saveReqs: it also forwards the player input a pending prompt or reaction
// waits on, and saves are only taken at action boundaries.
const saveQueueSize = 8

type ServerCtx struct {
	Cancel       bool
	CancelReason string
}

func (s *Server) sendPrompt(actorID types.ActorID, prompt *types.PromptCtx) {
	s.events <- EventPrompt{Prompt: *prompt, EventSnapshot: EventSnapshot{Snapshot: s.snap}, ActorID: actorID}
	i := <-s.playerInputs[actorID]
	if p, ok := i.(intent.IntentPromptResponse); ok {
		prompt.Choice = p.Prompt.Choice
		prompt.Yes = p.Prompt.Yes
		return
	}
	s.game.sink.Emit(trace.ErrorEvent("pulled the wrong event off the intent channel!", nil))
}

// NewServer creates the server for g. It adds the controller of each of g's
// player actors, wired to the client through the server's channels.
func NewServer(g *Game, cmds <-chan Command, evs chan<- ServerEvent) *Server {
	s := &Server{
		game:          g,
		cmds:          cmds,
		events:        evs,
		playerInputs:  make(map[types.ActorID]chan intent.Intent),
		playerChoices: make(map[types.ActorID]chan types.Choice),
		saveReqs:      make(chan CommandSave, saveQueueSize),
	}
	for _, id := range g.PlayerIDs() {
		s.playerInputs[id] = make(chan intent.Intent)
		s.playerChoices[id] = make(chan types.Choice)
		g.AddController(id, controller.NewPlayer(id,
			func(prompt *types.PromptCtx) { s.sendPrompt(id, prompt) },
			func(opts []types.ControllerOption) {
				s.events <- EventActions{ActorID: id, Options: opts}
			},
			func(opts []types.ControllerOption) {
				s.snapshot()
				s.events <- EventReaction{EventSnapshot: EventSnapshot{Snapshot: s.snap}, ActorID: id, ReactionOptions: opts}
			},
		))
	}
	g.react = s.react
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
		s.game.checkTransition()
		s.snapshot()
		s.events <- EventSnapshot{Snapshot: s.snap}
	}
}

// react is the Game's ReactFunc. It offers ev to the actor's controller and
// returns the reaction chosen. The controller decides whether ev opens a
// window for its actor; react drops anything that isn't a reaction, and pins
// the reactor and the event on what comes back.
func (s *Server) react(sink trace.Sink, actorID types.ActorID, ev events.Event) (intent.Intent, bool) {
	ctrl := s.game.controllers[actorID]
	if ctrl == nil {
		return nil, false
	}
	var ri intent.Intent
	cctx := controller.ControllerCtx{
		Sink:       sink,
		Emit:       func(i intent.Intent) { ri = i },
		Done:       func() {},
		NextChoice: func() types.Choice { return <-s.playerChoices[actorID] },
	}
	if err := ctrl.React(cctx, s.game.turnCtxs[actorID], ev); err != nil {
		sink.Emit(trace.ErrorEvent("react failed", err))
		return nil, false
	}
	if ri == nil {
		return nil, false
	}
	if ri.Origin() != intent.OriginReaction {
		sink.Emit(NewRouteError(fmt.Errorf("%s sent while waiting for a reaction", ri.Name())))
		return nil, false
	}
	r, ok := ri.WithActor(actorID).(intent.IntentReact)
	if !ok || r.FeatureInstanceID == types.InvalidFeatureInstanceID {
		return nil, false
	}
	r.Event = ev
	return r, true
}

// beginTurn opens the span every operation of actor's turn nests under.
func (s *Server) beginTurn(actor types.ActorID) (trace.Sink, func(map[string]any)) {
	return s.game.sink.BeginSpan(&trace.EventRaw{Name: "turn", Fields: map[string]any{"actor": actor}})
}

func (s *Server) runCombatTurn(ctx ServerCtx) error {
	actor := s.game.CurrentActor()
	ctrl := s.game.controllers[actor]
	if ctrl == nil {
		return fmt.Errorf("no controller for actor %+v", actor)
	}
	span, end := s.beginTurn(actor)
	defer end(nil)

	for {
		s.handleSaves()
		evts, err := s.act(span, ctrl, actor)
		if err != nil {
			return err
		}
		for _, e := range evts {
			if _, ok := e.(events.TurnEnded); ok {
				return s.game.AdvanceTurn()
			}
		}
		s.snapshot()
		s.events <- EventSnapshot{Snapshot: s.snap}
	}
}

// act reads one action from actor's controller and applies it under the turn
// span. Only a controller intent is accepted, and it is pinned to actor, so a
// controller can't act for another actor. It returns the events applied; a
// rejected or failed action is logged and applies nothing. Only the
// controller's own error is returned.
func (s *Server) act(span trace.Sink, ctrl controller.Controller, actor types.ActorID) ([]events.Event, error) {
	var emitted intent.Intent
	cctx := controller.ControllerCtx{
		Sink:       span,
		Emit:       func(i intent.Intent) { emitted = i },
		Done:       func() {},
		NextChoice: func() types.Choice { return s.nextChoice(actor) },
	}
	if err := ctrl.Act(cctx, s.game.turnCtxs[actor]); err != nil {
		return nil, err
	}
	if emitted == nil {
		return nil, nil
	}
	if emitted.Origin() != intent.OriginController {
		span.Emit(NewRouteError(fmt.Errorf("%s can't be sent as an action", emitted.Name())))
		return nil, nil
	}
	emitted = emitted.WithActor(actor)
	span.Emit(&trace.EventRaw{
		Lvl:    trace.Debug,
		Name:   "controller intent",
		Fields: map[string]any{"i": emitted},
	})
	evts, err := s.game.Apply(span, emitted)
	if err != nil {
		span.Emit(NewRouteError(err))
	}
	return evts, nil
}

func (s *Server) runExplorationTurn(ctx ServerCtx) error {
	actor := s.game.CurrentActor()
	ctrl := s.game.controllers[actor]
	if ctrl == nil {
		return fmt.Errorf("no controller for actor %+v", actor)
	}
	span, end := s.beginTurn(actor)
	defer end(nil)

	for {
		s.handleSaves()
		evts, err := s.act(span, ctrl, actor)
		if err != nil {
			return err
		}
		for _, e := range evts {
			switch e.(type) {
			case events.TurnEnded:
				return s.game.AdvanceTurn()
			case events.Attack:
				// Combat interrupts the exploration turn: no TurnEnded, no
				// Dispel. Return so the outer loop runs the first combat turn.
				s.game.EndExploration()
				s.game.StartCombat(s.game.allCombatants())
				return nil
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
		case CommandChoice:
			if ch, ok := s.playerChoices[c.ActorID]; ok {
				ch <- c.Choice
			} else {
				s.game.sink.Emit(trace.ErrorEvent("no player choice channel for actor", nil))
			}
		case CommandJoin:
			s.game.sink.Emit(&trace.EventRaw{
				Lvl:  trace.Debug,
				Name: "Received join",
			})
			s.mu.Lock()
			snap := s.snap
			s.mu.Unlock()
			s.events <- EventSnapshot{Snapshot: snap}
		case CommandSave:
			select {
			case s.saveReqs <- c:
			default:
				s.game.sink.Emit(trace.ErrorEvent(fmt.Sprintf("save to %s dropped: save queue full", c.Path), nil))
			}
		}
	}
	s.game.sink.Emit(&trace.EventRaw{
		Lvl:  trace.Debug,
		Scp:  "Server.eventLoop",
		Name: "done?",
	})
}

// handleSaves takes every queued save without blocking. Called from the turn
// loop only, at an action boundary.
func (s *Server) handleSaves() {
	for {
		select {
		case c := <-s.saveReqs:
			s.saveNow(c.Path)
		default:
			return
		}
	}
}

// nextChoice waits for the actor's next choice, taking any save requested
// meanwhile. Waiting for an action is a boundary; reaction and prompt waits
// are not, and read their channels directly.
func (s *Server) nextChoice(actorID types.ActorID) types.Choice {
	for {
		select {
		case ch := <-s.playerChoices[actorID]:
			return ch
		case c := <-s.saveReqs:
			s.saveNow(c.Path)
		}
	}
}

// saveNow writes the game to path. It reads live state, so it must run on the
// turn-loop goroutine.
func (s *Server) saveNow(path string) {
	s.game.sink.Emit(&trace.EventRaw{
		Lvl:  trace.Debug,
		Name: fmt.Sprintf("Saving to %s", path),
	})
	a, fi, ci, sp, ii, ar := types.CurrentIDCounters()
	gameParams := make(map[string]any)
	for k, p := range s.game.ToParams() {
		gameParams[k] = p.Get()
	}
	counters := savedata.IDCounters{Actor: a, FeatureInstance: fi, ClassInstance: ci, Spell: sp, ItemInstance: ii, Area: ar}
	if err := save.SaveState(s.game.state.Actors, s.game.state.Area, s.game.state.AreaSpec, gameParams, counters, path); err != nil {
		s.game.sink.Emit(trace.ErrorEvent("failed to save game", err))
	}
}
