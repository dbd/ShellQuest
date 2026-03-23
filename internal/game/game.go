package game

import (
	"github.com/dbd/ShellQuest/internal/controller"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/resolve"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
	"github.com/dbd/ShellQuest/internal/trace"
)

type Config struct {
	RNG      rand.RNG
	Sink     trace.Sink
	Registry *registry.Registry
}

type Game struct {
	state       *state.State
	rng         rand.RNG
	sink        trace.Sink
	capture     *trace.CaptureSink
	reg         *registry.Registry
	controllers map[types.ActorID]controller.Controller
	combat      *CombatState
	exploration *ExplorationState
	mode        Mode
}

func NewGame(cfg Config, s *state.State) *Game {
	c := trace.NewCaptureSink()
	sink := trace.NewMultiSink(cfg.Sink, c)
	s.Sink = sink
	return &Game{state: s,
		rng:         cfg.RNG,
		sink:        sink,
		capture:     c,
		reg:         cfg.Registry,
		controllers: make(map[types.ActorID]controller.Controller)}
}

func (g *Game) AddController(id types.ActorID, ctrl controller.Controller) {
	switch ctrl.(type) {
	case *controller.AIController:
		g.controllers[id] = controller.NewAI(id)
	case *controller.PlayerController:
		g.controllers[id] = controller.NewPlayer(id)
	}
}

func (g *Game) resolveCtx() resolve.Ctx {
	return resolve.Ctx{
		RNG:             g.rng,
		Sink:            g.sink,
		CombatantLookup: g.CombatantLookup,
		ActivatorLookup: g.ActivatorLookup,
		HoarderLookup:   g.HoarderLookup,
		ReactorLookup:   g.ReactorLookup,
		ActorPosLookup:  g.state.World.PosOf,
	}
}
func (g *Game) turnCtx(id types.ActorID) controller.TurnCtx {
	return controller.TurnCtx{
		ActorID:  id,
		State:    g.state,
		Registry: g.reg,
	}
}

func (g *Game) CombatantLookup(id types.ActorID) (resolve.Combatant, bool) {
	a, ok := g.state.Actors[id]
	return a, ok
}

func (g *Game) ActivatorLookup(id types.ActorID) (resolve.Activator, bool) {
	a, ok := g.state.Actors[id]
	return a, ok
}

func (g *Game) HoarderLookup(id types.ActorID) (resolve.Hoarder, bool) {
	a, ok := g.state.Actors[id]
	return a, ok
}

func (g *Game) ReactorLookup(id types.ActorID) (resolve.Reactor, bool) {
	a, ok := g.state.Actors[id]
	return a, ok
}
