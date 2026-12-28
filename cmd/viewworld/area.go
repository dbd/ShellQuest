package main

import (
	"errors"
	"fmt"
	"net/http"

	pcg_area "github.com/dbd/ShellQuest/internal/domain/procedural/area"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
)

// maxAreaSize is lower than maxSize because connecting spaces is slow.
const maxAreaSize = 200

var defaultAreaSpec = types.AreaGenerationSpec{
	Width:          60,
	Height:         60,
	Algo:           types.GridLayer{Kind: types.GeneratorCellularAutomata, FillRatio: 400, Iterations: 6},
	PostProcessors: []types.AreaGenerationPostProcessor{},
}

// renderedArea is the reply to an area render. Walls, Distances and Spaces hold
// one value per tile, row by row. Floor carved to connect spaces belongs to no
// space, so its Spaces value is -1 and its distance is 0.
type renderedArea struct {
	Width      int
	Height     int
	Walls      []bool
	Distances  []int
	Spaces     []int
	SpaceCount int
	WallMille  int
	Literal    string
}

func handleRenderArea(w http.ResponseWriter, r *http.Request) {
	var spec types.AreaGenerationSpec
	seed, err := readRequest(r, &spec)
	if err == nil {
		err = checkAreaSpec(spec)
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	spec.Seed = seed

	out, err := renderArea(spec)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, out)
}

func renderArea(spec types.AreaGenerationSpec) (renderedArea, error) {
	gen := pcg_area.Generator{Spec: spec, Rng: rand.NewSeeded(spec.Seed)}
	ga, err := gen.Generate()
	if err != nil {
		return renderedArea{}, err
	}

	spaceAt := make(map[types.Pos]int)
	for i, s := range ga.Spaces {
		for _, pos := range s.Tiles {
			spaceAt[pos] = i
		}
	}

	out := renderedArea{
		Width:      spec.Width,
		Height:     spec.Height,
		SpaceCount: len(ga.Spaces),
		Literal:    fmt.Sprintf("%#v", spec),
	}
	walls := 0
	for y := range spec.Height {
		for x := range spec.Width {
			pos := types.Pos{X: x, Y: y}
			wall := ga.Area.IsOpaque(pos)
			if wall {
				walls++
			}
			space, ok := spaceAt[pos]
			if !ok {
				space = -1
			}
			out.Walls = append(out.Walls, wall)
			out.Distances = append(out.Distances, ga.WallDistance[pos])
			out.Spaces = append(out.Spaces, space)
		}
	}
	out.WallMille = walls * 1000 / len(out.Walls)
	return out, nil
}

// checkAreaSpec reports every value that would break or hang the generator.
func checkAreaSpec(spec types.AreaGenerationSpec) error {
	var errs []error
	if spec.Width < 10 || spec.Width > maxAreaSize || spec.Height < 10 || spec.Height > maxAreaSize {
		errs = append(errs, fmt.Errorf("width and height must be 10 to %d", maxAreaSize))
	} else if fill := spec.Width * spec.Height * spec.Algo.FillRatio / 1000; fill > (spec.Width-2)*(spec.Height-2) {
		// The generator would look forever for another open tile to fill.
		errs = append(errs, errors.New("fill ratio is too high: it needs more tiles than there are inside the border"))
	}
	if spec.Algo.FillRatio < 0 {
		errs = append(errs, errors.New("fill ratio must be at least 0"))
	}
	if spec.Algo.Iterations < 0 || spec.Algo.Iterations > 100 {
		errs = append(errs, errors.New("iterations must be 0 to 100"))
	}
	return errors.Join(errs...)
}
