package world

import (
	"github.com/dbd/ShellQuest/internal/domain/procedural/world/terrain"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
	"github.com/dbd/ShellQuest/internal/rand"
)

type Generator struct {
	Spec  types.WorldGenerationSpec
	Rng   rand.RNG
	world *world.World
}

type GeneratedWorld struct {
	World         *world.World
	Rng           rand.RNG
	PreProcessors []types.WorldGenerationPreProcessor
}

func (g *Generator) Generate() (GeneratedWorld, error) {
	var err error
	g.world = world.New(g.Spec.Width, g.Spec.Height)
	g.generateTerrain()
	gw := GeneratedWorld{World: g.world, Rng: g.Rng, PreProcessors: g.Spec.PreProcessors}
	gw.preProcessors()
	terrain.SetTileBiomes(g.world)
	g.identifySpaces()
	terrain.UpdateLakes(g.world)
	terrain.SetSpaceBiomes(g.world, g.Rng)
	g.identifySpaces()
	return gw, err
}

func (g *Generator) generateTerrain() {
	terrain.Elevation(g.world, g.Spec, g.Rng)
	terrain.Moisture(g.world, g.Spec, g.Rng)
	terrain.Temperature(g.world, g.Spec, g.Rng)
	terrain.SeaLevel(g.world, g.Spec)
}
