package world

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
)

func testGenerator(width, height int, fillRatio float64, iterations int, algo types.WorldAlgorithm) *WorldGenerator {
	return &WorldGenerator{
		Spec: types.WorldGenerationSpec{
			Width:      width,
			Height:     height,
			FillRatio:  fillRatio,
			Iterations: iterations,
			Algo:       algo,
			Seed:       42,
		},
		Rng: rand.NewSeeded(42),
	}
}

func TestGenerate_ReturnsWorld(t *testing.T) {
	g := testGenerator(20, 20, 0.4, 2, types.WorldCellularAutomata)
	gw, err := g.Generate()
	if err != nil {
		t.Fatalf("Generate: unexpected error: %v", err)
	}
	if gw.World == nil {
		t.Fatal("Generate: want non-nil World")
	}
	if gw.World.Width != 20 || gw.World.Height != 20 {
		t.Errorf("dimensions: want 20x20, got %dx%d", gw.World.Width, gw.World.Height)
	}
}

func TestGenerate_DefaultAlgo(t *testing.T) {
	g := testGenerator(15, 15, 0.3, 1, "unknown_algo")
	gw, err := g.Generate()
	if err != nil {
		t.Fatalf("Generate (default algo): unexpected error: %v", err)
	}
	if gw.World == nil {
		t.Fatal("Generate (default algo): want non-nil World")
	}
}

func TestGenerate_SpacesIdentified(t *testing.T) {
	g := testGenerator(25, 25, 0.35, 3, types.WorldCellularAutomata)
	gw, err := g.Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if len(gw.Spaces) == 0 {
		t.Error("Spaces: want at least one space identified")
	}
}

func TestGenerate_WallDistancesPopulated(t *testing.T) {
	g := testGenerator(20, 20, 0.4, 2, types.WorldCellularAutomata)
	gw, err := g.Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if len(gw.WallDistance) == 0 {
		t.Error("WallDistance: want non-empty map")
	}
}

func TestCellularAutomataGenerate_Borders(t *testing.T) {
	g := testGenerator(20, 20, 0.4, 2, types.WorldCellularAutomata)
	w, err := g.CellularAutomataGenerate()
	if err != nil {
		t.Fatalf("CellularAutomataGenerate: %v", err)
	}

	for x := 0; x < g.Spec.Width; x++ {
		if !w.IsOpaque(types.Pos{X: x, Y: 0}) {
			t.Errorf("top border at x=%d is not a wall", x)
		}
		if !w.IsOpaque(types.Pos{X: x, Y: g.Spec.Height - 1}) {
			t.Errorf("bottom border at x=%d is not a wall", x)
		}
	}
	for y := 0; y < g.Spec.Height; y++ {
		if !w.IsOpaque(types.Pos{X: 0, Y: y}) {
			t.Errorf("left border at y=%d is not a wall", y)
		}
		if !w.IsOpaque(types.Pos{X: g.Spec.Width - 1, Y: y}) {
			t.Errorf("right border at y=%d is not a wall", y)
		}
	}
}

func TestCellularAutomataGenerate_Dimensions(t *testing.T) {
	g := testGenerator(15, 12, 0.3, 1, types.WorldCellularAutomata)
	w, err := g.CellularAutomataGenerate()
	if err != nil {
		t.Fatalf("CellularAutomataGenerate: %v", err)
	}
	if w.Width != 15 || w.Height != 12 {
		t.Errorf("dimensions: want 15x12, got %dx%d", w.Width, w.Height)
	}
}

func TestCellularAutomataGenerate_NoIterations(t *testing.T) {
	g := testGenerator(20, 20, 0.4, 0, types.WorldCellularAutomata)
	w, err := g.CellularAutomataGenerate()
	if err != nil {
		t.Fatalf("CellularAutomataGenerate (0 iterations): %v", err)
	}
	if w == nil {
		t.Fatal("want non-nil world with 0 iterations")
	}
}

func TestConnectSpaces_DoesNotPanic(t *testing.T) {
	g := testGenerator(30, 30, 0.5, 2, types.WorldCellularAutomata)
	gw, err := g.Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	// ConnectSpaces is already called by Generate; calling it again verifies idempotency.
	gw.ConnectSpaces()
}

func TestGenerate_Deterministic(t *testing.T) {
	spec := types.WorldGenerationSpec{
		Width: 20, Height: 20, FillRatio: 0.4, Iterations: 2,
		Algo: types.WorldCellularAutomata, Seed: 99,
	}
	g1 := &WorldGenerator{Spec: spec, Rng: rand.NewSeeded(99)}
	g2 := &WorldGenerator{Spec: spec, Rng: rand.NewSeeded(99)}

	gw1, err := g1.Generate()
	if err != nil {
		t.Fatalf("Generate g1: %v", err)
	}
	gw2, err := g2.Generate()
	if err != nil {
		t.Fatalf("Generate g2: %v", err)
	}

	if gw1.World.Width != gw2.World.Width || gw1.World.Height != gw2.World.Height {
		t.Error("deterministic: dimensions differ between identical seeds")
	}
	if len(gw1.Spaces) != len(gw2.Spaces) {
		t.Errorf("deterministic: space count differs: %d vs %d", len(gw1.Spaces), len(gw2.Spaces))
	}
}
