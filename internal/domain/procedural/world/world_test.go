package world

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
)

func TestGenerate_WorldIsSpecSize(t *testing.T) {
	spec := types.WorldGenerationSpec{Width: 40, Height: 25, Seed: 42}
	g := Generator{Spec: spec, Rng: rand.NewSeeded(spec.Seed)}

	gw, err := g.Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	if gw.World.Width != spec.Width || gw.World.Height != spec.Height {
		t.Errorf("size = %dx%d, want %dx%d", gw.World.Width, gw.World.Height, spec.Width, spec.Height)
	}
}
