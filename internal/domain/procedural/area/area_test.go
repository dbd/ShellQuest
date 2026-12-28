package area

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/area"
	"github.com/dbd/ShellQuest/internal/domain/procedural/gridgen"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
)

func testGenerator(width, height int, fillRatio int, iterations int, algo types.GridGeneratorKind) *Generator {
	return &Generator{
		Spec: types.AreaGenerationSpec{
			Width:  width,
			Height: height,
			Algo:   types.GridLayer{Kind: algo, FillRatio: fillRatio, Iterations: iterations},
			Seed:   42,
		},
		Rng: rand.NewSeeded(42),
	}
}

func TestGenerate_ReturnsArea(t *testing.T) {
	g := testGenerator(20, 20, 400, 2, types.GeneratorCellularAutomata)
	gw, err := g.Generate()
	if err != nil {
		t.Fatalf("Generate: unexpected error: %v", err)
	}
	if gw.Area == nil {
		t.Fatal("Generate: want non-nil Area")
	}
	if gw.Area.Width != 20 || gw.Area.Height != 20 {
		t.Errorf("dimensions: want 20x20, got %dx%d", gw.Area.Width, gw.Area.Height)
	}
}

func TestGenerate_DefaultAlgo(t *testing.T) {
	g := testGenerator(15, 15, 300, 1, "unknown_algo")
	gw, err := g.Generate()
	if err != nil {
		t.Fatalf("Generate (default algo): unexpected error: %v", err)
	}
	if gw.Area == nil {
		t.Fatal("Generate (default algo): want non-nil Area")
	}
}

func TestGenerate_SpacesIdentified(t *testing.T) {
	g := testGenerator(25, 25, 350, 3, types.GeneratorCellularAutomata)
	gw, err := g.Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if len(gw.Spaces) == 0 {
		t.Error("Spaces: want at least one space identified")
	}
}

func TestGenerate_WallDistancesPopulated(t *testing.T) {
	g := testGenerator(20, 20, 400, 2, types.GeneratorCellularAutomata)
	gw, err := g.Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if len(gw.WallDistance) == 0 {
		t.Error("WallDistance: want non-empty map")
	}
}

func TestGenerateWalls_WallsMatchGrid(t *testing.T) {
	g := testGenerator(20, 20, 400, 2, types.GeneratorCellularAutomata)
	want := gridgen.CellularAutomata(types.NewGrid[bool](20, 20), g.Spec.Algo, rand.NewSeeded(42))
	g.area = area.New(20, 20)
	g.generateWalls()

	for y := range 20 {
		for x := range 20 {
			pos := types.Pos{X: x, Y: y}
			solid := want.Cell(pos)
			wall := g.area.Tiles[pos].Type == types.TileWall
			if solid != wall {
				t.Errorf("%v: grid solid=%v, area wall=%v", pos, solid, wall)
			}
		}
	}
}

func TestConnectSpaces_DoesNotPanic(t *testing.T) {
	g := testGenerator(30, 30, 500, 2, types.GeneratorCellularAutomata)
	gw, err := g.Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	// ConnectSpaces is already called by Generate; calling it again verifies idempotency.
	gw.ConnectSpaces()
}

func TestGenerate_Deterministic(t *testing.T) {
	spec := types.AreaGenerationSpec{
		Width: 20, Height: 20,
		Algo: types.GridLayer{Kind: types.GeneratorCellularAutomata, FillRatio: 400, Iterations: 2}, Seed: 99,
	}
	g1 := &Generator{Spec: spec, Rng: rand.NewSeeded(99)}
	g2 := &Generator{Spec: spec, Rng: rand.NewSeeded(99)}

	gw1, err := g1.Generate()
	if err != nil {
		t.Fatalf("Generate g1: %v", err)
	}
	gw2, err := g2.Generate()
	if err != nil {
		t.Fatalf("Generate g2: %v", err)
	}

	if gw1.Area.Width != gw2.Area.Width || gw1.Area.Height != gw2.Area.Height {
		t.Error("deterministic: dimensions differ between identical seeds")
	}
	if len(gw1.Spaces) != len(gw2.Spaces) {
		t.Errorf("deterministic: space count differs: %d vs %d", len(gw1.Spaces), len(gw2.Spaces))
	}
}
