package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/dbd/ShellQuest/internal/adapters/save"
	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/domain/controller"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/feature/class"
	"github.com/dbd/ShellQuest/internal/domain/feature/effects"
	"github.com/dbd/ShellQuest/internal/domain/feature/species"
	pcg_world "github.com/dbd/ShellQuest/internal/domain/procedural/world"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/game"
	"github.com/dbd/ShellQuest/internal/rand"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
	"github.com/dbd/ShellQuest/internal/trace"
	"github.com/dbd/ShellQuest/internal/ui/ebit"
	eb "github.com/hajimehoshi/ebiten/v2"
)

func main() {
	loadPath := flag.String("load", "", "path to save file to load")
	contentDir := flag.String("content-dir", "content", "path to the content directory")
	debug := flag.Bool("debug", false, "enable debugging info")
	flag.Parse()

	ssink, err := trace.NewFileSink("espsq_server.log")
	if err != nil {
		log.Fatal("failed to create server log trace")
	}
	csink, err := trace.NewFileSink("espsq_client.log")
	if err != nil {
		log.Fatal("failed to create client log trace")
	}

	features := feature.NewRegistry()
	for _, register := range []func(*feature.Registry) error{
		species.RegisterAll, class.RegisterAll, feature.RegisterAll, effects.RegisterAll,
	} {
		if err := register(features); err != nil {
			log.Fatal("failed to register features: " + err.Error())
		}
	}
	reg, err := registry.LoadDir(*contentDir, features)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load content from %s:\n%v\n", *contentDir, err)
		os.Exit(1)
	}
	registry.GlobalRegistry = reg

	var g *game.Game
	var playerIDs []types.ActorID
	fac, err := state.NewFactory(features, reg.Items, ssink)
	if err != nil {
		log.Fatal("failed to create factory: " + err.Error())
	}

	if *loadPath != "" {
		sf, err := save.Load(*loadPath)
		if err != nil {
			log.Fatal("failed to load save: " + err.Error())
		}
		s, gameParams, err := save.Reconstruct(sf, fac)
		if err != nil {
			log.Fatal("failed to reconstruct state: " + err.Error())
		}
		var seed uint64
		switch v := gameParams["rng_seed"].(type) {
		case uint64:
			seed = v
		case float64:
			seed = uint64(v)
		}
		rng := rand.NewSeeded(seed)
		g = game.NewGame(game.Config{RNG: rng, Seed: seed, Params: gameParams, Sink: ssink, Registry: reg, Debug: *debug}, s)
		playerIDs = g.PlayerIDs()
		playerSet := make(map[types.ActorID]bool, len(playerIDs))
		for _, id := range playerIDs {
			playerSet[id] = true
		}
		for id := range s.Actors {
			if !playerSet[id] {
				g.AddController(id, controller.NewAI(id))
			}
		}
	} else {
		seed := rand.NewUInt64()
		rng := rand.NewSeeded(seed)
		spec := types.WorldGenerationSpec{
			Width:          60,
			Height:         60,
			FillRatio:      0.40,
			Iterations:     6,
			Algo:           types.WorldCellularAutomata,
			Seed:           seed,
			PostProcessors: []types.WorldGenerationPostProcessor{types.ThreeSideDelete},
		}
		gen := pcg_world.WorldGenerator{Spec: spec, Rng: rng}
		gw, err := gen.Generate()
		if err != nil {
			log.Fatal("failed to generate world: " + err.Error())
		}
		s, err := fac.NewState(state.StateConfig{Sink: ssink, World: gw.World, WorldSpec: spec})
		if err != nil {
			log.Fatal("failed to create state")
		}
		g = game.NewGame(game.Config{RNG: rng, Seed: seed, Sink: ssink, Registry: reg, Debug: *debug}, s)

		ba, err := dummies.NewWizard(fac)
		if err != nil {
			log.Fatal("failed to create Bobert: " + err.Error())
		}
		if err := s.AddActor(ba); err != nil {
			log.Fatal(err)
		}
		if err := s.World.PlaceActor(ba.ID(), gw.World.Spaces[0].Centers[0]); err != nil {
			log.Fatal(err)
		}

		ga, err := dummies.NewGoblin(fac)
		if err != nil {
			log.Fatal("failed to create Gorwin: " + err.Error())
		}
		if err := s.World.PlaceActor(ga.ID(), gw.World.Spaces[len(gw.World.Spaces)-1].Centers[0]); err != nil {
			log.Fatal(err)
		}
		if err := s.AddActor(ga); err != nil {
			log.Fatal(err)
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

	cl := client.New(playerIDs, cmds, evts, csink, *debug)

	eb.SetWindowSize(ebit.ScreenWidth, ebit.ScreenHeight)
	eb.SetWindowTitle("espsq")
	eg, err := ebit.NewGame(cl, csink)
	if err != nil {
		log.Fatal(err)
	}
	if err := eb.RunGame(eg); err != nil && !errors.Is(err, eb.Termination) {
		log.Fatal(err)
	}
}
