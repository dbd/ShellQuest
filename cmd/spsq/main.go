package main

import (
	"flag"

	tea "charm.land/bubbletea/v2"
	"github.com/dbd/ShellQuest/internal/adapters/save"
	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/domain/controller"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/game"
	"github.com/dbd/ShellQuest/internal/rand"
	"github.com/dbd/ShellQuest/internal/trace"
	ui "github.com/dbd/ShellQuest/internal/ui/tui"
)

func main() {
	loadPath := flag.String("load", "", "path to save file to load")
	flag.Parse()

	ssink, err := trace.NewFileSink("spsq_server.log")
	if err != nil {
		panic("failed to create server log trace")
	}
	csink, err := trace.NewFileSink("spsq_client.log")
	if err != nil {
		panic("failed to create server log trace")
	}

	reg := registry.New()

	var g *game.Game
	var playerIDs []types.ActorID
	fac, err := state.NewFactory(nil, nil, ssink)

	if err != nil {
		panic("failed to create factory: " + err.Error())
	}

	if *loadPath != "" {
		sf, err := save.Load(*loadPath)
		if err != nil {
			panic("failed to load save: " + err.Error())
		}
		s, gameParams, err := save.Reconstruct(sf, fac)
		if err != nil {
			panic("failed to reconstruct state: " + err.Error())
		}

		var seed uint64
		switch v := gameParams["rng_seed"].(type) {
		case uint64:
			seed = v
		case float64:
			seed = uint64(v)
		}
		rng := rand.NewSeeded(seed)
		g = game.NewGame(game.Config{RNG: rng, Seed: seed, Params: gameParams, Sink: ssink, Registry: reg}, s)

		playerIDs = g.PlayerIDs()
		playerSet := make(map[types.ActorID]bool, len(playerIDs))
		for _, id := range playerIDs {
			playerSet[id] = true
		}
		for id := range s.Actors {
			if playerSet[id] {
				g.AddController(id, controller.NewPlayer(id, nil))
			} else {
				g.AddController(id, controller.NewAI(id))
			}
		}
	} else {
		s, err := fac.NewState(state.StateConfig{Sink: ssink})
		if err != nil {
			panic("failed to create state")
		}

		seed := rand.NewUInt64()
		rng := rand.NewSeeded(seed)
		g = game.NewGame(game.Config{RNG: rng, Seed: seed, Sink: ssink, Registry: reg}, s)

		ac := map[string]any{
			"name":          "Bobert",
			"hp":            30,
			"maxHp":         30,
			"baseMoveSpeed": types.DistanceFeet(30),
			"groups":        []types.GroupKey{types.GroupKeyAdventurer},
		}
		ba, err := fac.NewActor(ac)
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
		g.AddController(ba.ID(), controller.NewPlayer(ba.ID(), nil))

		ac = map[string]any{
			"name":          "Gorwin",
			"hp":            30,
			"maxHp":         30,
			"baseMoveSpeed": types.DistanceFeet(30),
			"groups":        []types.GroupKey{types.GroupKeyGoblin},
		}
		ga, err := fac.NewActor(ac)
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
		g.AddController(ga.ID(), controller.NewAI(ga.ID()))
		g.StartCombat([]types.ActorID{ga.ID(), ba.ID()})

		playerIDs = []types.ActorID{ba.ID()}
		g.SetPlayerIDs(playerIDs)
	}

	cmds := make(chan game.Command)
	evts := make(chan game.ServerEvent, 1)

	srv := game.NewServer(g, cmds, evts)
	go func() {
		if err := srv.Run(game.ServerCtx{}); err != nil {
			ssink.Emit(&trace.EventRaw{Lvl: trace.Error, Name: err.Error()})
		}
	}()

	cl := client.New(playerIDs, cmds, evts, csink)
	m := ui.NewModel(cl)
	if _, err := tea.NewProgram(m).Run(); err != nil {
		panic(err)
	}
}
