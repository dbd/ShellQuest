package main

import (
	"fmt"
	"math"
	"strconv"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	pcg_world "github.com/dbd/ShellQuest/internal/domain/procedural/world"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
	"github.com/dbd/ShellQuest/internal/rand"
)

var ocean = lipgloss.NewStyle().Foreground(lipgloss.Color("12"))

func main() {
	spec := types.WorldGenerationSpec{
		Width:  200,
		Height: 200,
		Elevation: []types.GridLayer{
			{Kind: types.GeneratorPerlin, Scale: 64, Weight: 1, Octaves: 5, Persistence: 500},
			{Kind: types.GeneratorPerlin, Scale: 32, Weight: 1, Octaves: 5, Persistence: 500},
		},
		Moisture: []types.GridLayer{
			{Kind: types.GeneratorPerlin, Scale: 48, Weight: 1, Octaves: 4, Persistence: 500},
		},
		Temperature: types.TemperatureSpec{
			Layers: []types.GridLayer{
				{Kind: types.GeneratorPerlin, Scale: 64, Weight: 1, Octaves: 3, Persistence: 500},
			},
			ElevationWeight:   1,
			TemperatureWeight: 1,
		},
		SeaLevel:      300,
		PreProcessors: []types.WorldGenerationPreProcessor{},
	}
	//rng := rand.NewSeeded(rand.NewUInt64())
	rng := rand.NewSeeded(uint64(5231))
	gen := pcg_world.Generator{
		Spec: spec,
		Rng:  rng,
	}

	gw, err := gen.Generate()
	if err != nil {
		panic(err)
	}
	lipgloss.Writer.Profile = colorprofile.TrueColor

	printMap("elevation", gw.World, true, func(t world.Tile) uint64 { return t.Elevation })
	//printMap("moisture", gw.World, false, func(t world.Tile) uint64 { return t.Moisture })
	//printMap("temperature", gw.World, false, func(t world.Tile) uint64 { return t.Temperature })
	//fmt.Println(rng.Seed())
}

// printMap prints one value per tile as a digit, 0 for the map's lowest and 9
// for its highest. showOcean colors the ocean tiles blue.
func printMap(name string, w *world.World, showOcean bool, value func(world.Tile) uint64) {
	low, high := uint64(math.MaxUint64), uint64(0)
	for _, t := range w.Tiles {
		v := value(t)
		// Forced ocean edges have elevation 0, far below any noise. Counting
		// them would squeeze the rest of the map into the top few digits.
		if v == 0 {
			continue
		}
		low = min(low, v)
		high = max(high, v)
	}
	// Dividing first keeps this inside uint64; the +1 keeps the highest at 9.
	step := (high-low)/10 + 1

	fmt.Println(name)
	for y := range w.Height {
		for x := range w.Width {
			t := w.Tiles[types.Pos{X: x, Y: y}]
			char := strconv.FormatUint((max(value(t), low)-low)/step, 10)
			if showOcean && t.Biome == types.BiomeOcean {
				char = ocean.Render(char)
			}
			if _, err := lipgloss.Print(char); err != nil {
				panic(err)
			}
		}
		fmt.Println()
	}
}
