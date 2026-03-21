package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/controller"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/game"
	"github.com/dbd/ShellQuest/internal/rand"
	"github.com/dbd/ShellQuest/internal/trace"
	ui "github.com/dbd/ShellQuest/internal/ui/tui"
)

func main() {
	rng := rand.New()
	ssink, err := trace.NewFileSink("spsq_server.log")
	if err != nil {
		panic("failed to create server log trace")
	}
	csink, err := trace.NewFileSink("spsq_client.log")
	if err != nil {
		panic("failed to create server log trace")
	}

	feat_reg := feature.NewRegistry()
	reg := registry.New()
	f := state.Factory{FeatureRegistry: feat_reg}
	s, err := f.NewState(state.StateConfig{Sink: ssink})
	if err != nil {
		panic("failed to create state")
	}
	g := game.NewGame(game.Config{RNG: rng, Sink: ssink, Registry: reg}, s)
	ac := state.ActorConfig{
		ActorID:       types.NewActorID(),
		Name:          "Bobert",
		Hp:            30,
		Maxhp:         30,
		BaseMoveSpeed: types.DistanceFeet(30),
	}
	ba, err := f.NewActor(ac)
	if err != nil {
		panic("failed to create Bobert")
	}
	err = s.AddActor(ba)
	if err != nil {
		panic(err)
	}
	err = s.World.PlaceActor(ba.ID(), types.Pos{X: 2, Y: 2})
	if err != nil {
		panic(err)
	}
	g.AddController(ba.ID(), controller.NewPlayer(ac.ActorID))
	ac = state.ActorConfig{
		ActorID:       types.NewActorID(),
		Name:          "Gorwin",
		Hp:            30,
		Maxhp:         30,
		BaseMoveSpeed: types.DistanceFeet(30),
	}
	ga, err := f.NewActor(ac)
	if err != nil {
		panic("failed to create Gorwin")
	}
	err = s.World.PlaceActor(ga.ID(), types.Pos{X: 4, Y: 4})
	if err != nil {
		panic(err)
	}
	err = s.AddActor(ga)
	if err != nil {
		panic(err)
	}
	g.AddController(ga.ID(), controller.NewAI(ac.ActorID))
	g.StartCombat([]types.ActorID{ga.ID(), ba.ID()})

	cmds := make(chan game.Command)
	evts := make(chan game.ServerEvent, 1)

	srv := game.NewServer(g, cmds, evts)
	go func() {
		if err := srv.Run(game.ServerCtx{}); err != nil {
			ssink.Emit(&trace.EventRaw{Lvl: trace.Error, Name: err.Error()})
		}
	}()

	// Drain server events; the TUI renderer will replace this.
	cl := client.New([]types.ActorID{ba.ID()}, cmds, evts, csink)
	m := ui.NewModel(cl)
	if _, err := tea.NewProgram(m, tea.WithAltScreen()).Run(); err != nil {
		panic(err)
	}
}
