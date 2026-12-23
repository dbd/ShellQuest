package world

import (
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
	"github.com/dbd/ShellQuest/internal/rand"
)

type Generator struct {
	Spec types.WorldGenerationSpec
	Rng  rand.RNG
}

type GeneratedWorld struct {
	World         *world.World
	Rng           rand.RNG
	PreProcessors []types.WorldGenerationPreProcessor
}

func (g *Generator) Generate() (GeneratedWorld, error) {
	var err error
	w := world.New(g.Spec.Width, g.Spec.Height)
	gw := GeneratedWorld{World: w, Rng: g.Rng, PreProcessors: g.Spec.PreProcessors}
	return gw, err
}
