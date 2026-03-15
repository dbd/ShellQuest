package game

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/controller"
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/trace"
)

type Server struct {
	game   *Game
	cmds   <-chan Command
	events chan<- ServerEvent
}

type ServerCtx struct {
	Cancel       bool
	CancelReason string
}

func NewServer(g *Game, cmds <-chan Command, evs chan<- ServerEvent) *Server {
	return &Server{game: g, cmds: cmds, events: evs}
}

func (s *Server) Run(ctx ServerCtx) error {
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
		s.game.sink.Emit(&trace.EventRaw{
			Lvl:  trace.Debug,
			Scp:  "server.run",
			Name: "sending Snapshot",
		})
		s.events <- ServerEvent{Snapshot: s.game.Snapshot()}
	}
}

func (s *Server) runCombatTurn(ctx ServerCtx) error {
	actor := s.game.CurrentActor()
	ctrl := s.game.controllers[actor]

	var i intent.Intent
	switch c := ctrl.(type) {
	case *controller.PlayerController:
		cmd := <-s.cmds
		i = cmd.Intent
	case *controller.AIController:
		var err error
		i, err = c.NextIntent(controller.ControllerCtx{Sink: s.game.sink}, s.game.turnCtx(actor))
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("no controller for actor %+v", actor)
	}

	var evts []events.Event
	if i != nil {
		var err error
		evts, err = s.game.Route(i)
		if err != nil {
			return err
		}
	}
	s.game.Apply(evts)
	return s.game.AdvanceTurn()
}

func (s *Server) runExplorationTurn(ctx ServerCtx) error {
	actor := s.game.CurrentActor()
	ctrl := s.game.controllers[actor]

	var i intent.Intent
	switch c := ctrl.(type) {
	case *controller.PlayerController:
		cmd := <-s.cmds
		i = cmd.Intent
	case *controller.AIController:
		var err error
		i, err = c.NextIntent(controller.ControllerCtx{Sink: s.game.sink}, s.game.turnCtx(actor))
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("no controller for actor %+v", actor)
	}

	evts, err := s.game.Route(i)
	if err != nil {
		return err
	}
	for _, evt := range evts {
		if evt.EventKind() == "Engage" {
			s.game.EndExploration()
			s.game.StartCombat(s.game.allCombatants())
		}
	}
	s.game.Apply(evts)
	return s.game.AdvanceTurn()
}
