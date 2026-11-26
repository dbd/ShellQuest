package game

import (
	"encoding/hex"

	"github.com/dbd/ShellQuest/internal/domain/controller"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/resolve"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
	"github.com/dbd/ShellQuest/internal/trace"
)

type Config struct {
	RNG      rand.RNG
	Seed     uint64
	Sink     trace.Sink
	Registry *registry.Registry
	Params   map[string]any
	Debug    bool
}

type Game struct {
	state       *state.State
	rng         rand.RNG
	seed        uint64
	sink        trace.Sink
	capture     *trace.CaptureSink
	reg         *registry.Registry
	controllers map[types.ActorID]controller.Controller
	turnCtxs    map[types.ActorID]controller.TurnCtx
	playerIDs   []types.ActorID
	combat      *CombatState
	exploration *ExplorationState
	mode        Mode
	debug       bool
	ops         types.OperationID
	react       ReactFunc
}

func NewGame(cfg Config, s *state.State) *Game {
	c := trace.NewCaptureSink()
	sink := trace.NewMultiSink(cfg.Sink, c)
	s.Sink = sink
	g := &Game{state: s,
		rng:         cfg.RNG,
		seed:        cfg.Seed,
		sink:        sink,
		capture:     c,
		reg:         cfg.Registry,
		controllers: make(map[types.ActorID]controller.Controller),
		turnCtxs:    make(map[types.ActorID]controller.TurnCtx),
		debug:       cfg.Debug,
	}
	types.ApplyParams(g.ToParams(), cfg.Params)
	return g
}

func (g *Game) PlayerIDs() []types.ActorID { return g.playerIDs }

func (g *Game) SetPlayerIDs(ids []types.ActorID) { g.playerIDs = ids }

func (g *Game) AddController(id types.ActorID, ctrl controller.Controller) {
	g.controllers[id] = ctrl
	g.turnCtxs[id] = g.turnCtx(id)
}

func (g *Game) resolveCtx(sink trace.Sink, opID types.OperationID) resolve.Ctx {
	return resolve.Ctx{
		RNG:              g.rng,
		Sink:             sink,
		OperationID:      opID,
		World:            g.state.World,
		CombatantLookup:  g.CombatantLookup,
		ActivatorLookup:  g.ActivatorLookup,
		HoarderLookup:    g.HoarderLookup,
		ReactorLookup:    g.ReactorLookup,
		ControllerLookup: g.ControllerLookup,
		TurnActorLookup:  g.TurnActorLookup,
		CasterLookup:     g.CasterLookup,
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

func (g *Game) ControllerLookup(id types.ActorID) (controller.Controller, bool) {
	a, ok := g.controllers[id]
	return a, ok
}

func (g *Game) TurnActorLookup(id types.ActorID) (resolve.TurnActor, bool) {
	a, ok := g.state.Actors[id]
	return a, ok
}

func (g *Game) CasterLookup(id types.ActorID) (resolve.Caster, bool) {
	a, ok := g.state.Actors[id]
	return a, ok
}

func (g *Game) ToParams() types.Params {
	modeSet := func(v any) {
		if Mode(v.(int)) == CombatMode {
			g.mode = CombatMode
			if g.combat == nil {
				g.combat = &CombatState{}
			}
		} else {
			g.mode = ExplorationMode
			if g.exploration == nil {
				g.exploration = &ExplorationState{}
			}
		}
	}
	orderGet := func() any {
		order := []uint64{}
		var o []types.ActorID
		if g.mode == ExplorationMode {
			o = g.exploration.order
		} else {
			o = g.combat.order
		}
		for _, aid := range o {
			order = append(order, uint64(aid))
		}
		return order
	}
	orderSet := func(v any) {
		o := v.([]uint64)
		if g.mode == ExplorationMode {
			if g.exploration == nil {
				g.exploration = &ExplorationState{}
			}
			for _, id := range o {
				g.exploration.order = append(g.exploration.order, types.ActorID(id))
			}
		} else {
			if g.combat == nil {
				g.combat = &CombatState{}
			}
			for _, id := range o {
				g.combat.order = append(g.combat.order, types.ActorID(id))
			}
		}
	}
	indexSet := func(v any) {
		if g.mode == ExplorationMode {
			if g.exploration == nil {
				g.exploration = &ExplorationState{}
			}
			g.exploration.index = v.(int)
		} else {
			if g.combat == nil {
				g.combat = &CombatState{}
			}
			g.combat.index = v.(int)
		}
	}
	indexGet := func() any {
		if g.mode == ExplorationMode {
			return g.exploration.index
		} else {
			return g.combat.index
		}
	}
	params := types.Params{
		"rng_seed": {
			Default: uint64(0),
			Hint:    types.HintID,
			Get:     func() any { return g.seed },
			Set:     func(v any) { g.seed = v.(uint64) },
		},
		// Hex-encoded RNG position so a load continues the dice sequence instead of
		// restarting from rng_seed. Empty (e.g. an older save) keeps the seeded RNG.
		"rng_state": {
			Default: "",
			Hint:    types.HintString,
			Get: func() any {
				if g.rng == nil {
					return ""
				}
				data, err := g.rng.MarshalState()
				if err != nil {
					g.sink.Emit(trace.ErrorEvent("failed to marshal rng state", err))
					return ""
				}
				return hex.EncodeToString(data)
			},
			Set: func(v any) {
				str := v.(string)
				if str == "" || g.rng == nil {
					return
				}
				data, err := hex.DecodeString(str)
				if err == nil {
					err = g.rng.RestoreState(data)
				}
				if err != nil {
					g.sink.Emit(trace.ErrorEvent("failed to restore rng state", err))
				}
			},
		},
		"player_ids": {
			Default: []uint64{},
			Hint:    types.HintIDs,
			Get: func() any {
				ids := make([]uint64, len(g.playerIDs))
				for i, id := range g.playerIDs {
					ids[i] = uint64(id)
				}
				return ids
			},
			Set: func(v any) {
				ids := v.([]uint64)
				g.playerIDs = make([]types.ActorID, len(ids))
				for i, id := range ids {
					g.playerIDs[i] = types.ActorID(id)
				}
			},
		},
		"mode": {
			Default: 1,
			Hint:    types.HintInt,
			Get:     func() any { return int(g.mode) },
			Set:     modeSet,
		},
		"order": {
			Default: []uint64{},
			Hint:    types.HintIDs,
			Get:     orderGet,
			Set:     orderSet,
		},
		"index": {
			Default: 0,
			Hint:    types.HintInt,
			Get:     indexGet,
			Set:     indexSet,
		},
		"round": {
			Default: 0,
			Hint:    types.HintInt,
			Get: func() any {
				if g.combat != nil {
					return g.combat.round
				}
				return 0
			},
			Set: func(v any) {
				if g.combat == nil {
					g.combat = &CombatState{}
				}
				g.combat.round = v.(int)
			},
		},
	}

	return params
}
