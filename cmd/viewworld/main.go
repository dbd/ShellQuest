package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strconv"

	pcg_world "github.com/dbd/ShellQuest/internal/domain/procedural/world"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
)

//go:embed index.html
var page []byte

// maxSize keeps a mistyped width or height from hanging the server.
const maxSize = 1000

var defaultSpec = types.WorldGenerationSpec{
	Width:  500,
	Height: 500,
	Elevation: []types.GridLayer{
		{Kind: types.GeneratorPerlin, Scale: 151, Weight: 5, Octaves: 7, Persistence: 500},
		{Kind: types.GeneratorPerlin, Scale: 106, Weight: 3, Octaves: 6, Persistence: 649},
		{Kind: types.GeneratorPerlin, Scale: 136, Weight: 1, Octaves: 4, Persistence: 518},
	},
	Moisture: []types.GridLayer{
		{Kind: types.GeneratorPerlin, Scale: 117, Weight: 1, Octaves: 4, Persistence: 500},
	},
	Temperature: types.TemperatureSpec{
		Layers: []types.GridLayer{
			{Kind: types.GeneratorPerlin, Scale: 129, Weight: 1, Octaves: 3, Persistence: 500},
		},
		ElevationWeight:   1,
		TemperatureWeight: 1,
	},
	SeaLevel:      275,
	PreProcessors: []types.WorldGenerationPreProcessor{},
}

// rendered is the reply to a render: each map as a PNG, the biome map's legend,
// and the spec as Go.
type rendered struct {
	Biome       []byte
	Legend      []legendEntry
	Elevation   []byte
	Moisture    []byte
	Temperature []byte
	WaterMille  int
	Literal     string
}

func main() {
	addr := flag.String("addr", "localhost:8085", "address to listen on")
	flag.Parse()

	http.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if _, err := w.Write(page); err != nil {
			log.Print(err)
		}
	})
	http.HandleFunc("GET /spec", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, defaultSpec)
	})
	http.HandleFunc("GET /seed", func(w http.ResponseWriter, _ *http.Request) {
		// A string, because JavaScript numbers can't hold every uint64.
		writeJSON(w, strconv.FormatUint(rand.NewUInt64(), 10))
	})
	http.HandleFunc("POST /render", handleRender)
	http.HandleFunc("GET /area/spec", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, defaultAreaSpec)
	})
	http.HandleFunc("POST /area/render", handleRenderArea)

	fmt.Printf("viewworld: http://%s\n", *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}

// readRequest decodes the body into spec and returns the seed from the query.
func readRequest(r *http.Request, spec any) (uint64, error) {
	seed, err := strconv.ParseUint(r.URL.Query().Get("seed"), 10, 64)
	if err != nil {
		return 0, errors.New("seed must be a whole number from 0 to 18446744073709551615")
	}
	return seed, json.NewDecoder(r.Body).Decode(spec)
}

func handleRender(w http.ResponseWriter, r *http.Request) {
	var spec types.WorldGenerationSpec
	seed, err := readRequest(r, &spec)
	if err == nil {
		err = checkSpec(spec)
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	out, err := render(spec, seed, r.URL.Query().Get("ocean") == "true")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, out)
}

func render(spec types.WorldGenerationSpec, seed uint64, showOcean bool) (rendered, error) {
	gen := pcg_world.Generator{Spec: spec, Rng: rand.NewSeeded(seed)}
	gw, err := gen.Generate()
	if err != nil {
		return rendered{}, err
	}

	biome, errB := drawBiomes(gw.World)
	elevation, errE := drawMap(gw.World, elevationRamp, showOcean, elevationOf)
	moisture, errM := drawMap(gw.World, moistureRamp, showOcean, moistureOf)
	temperature, errT := drawMap(gw.World, temperatureRamp, showOcean, temperatureOf)

	water := 0
	for _, t := range gw.World.Tiles {
		if slices.Contains(types.BiomesWater, t.Biome) {
			water++
		}
	}
	return rendered{
		Biome:       biome,
		Legend:      biomeLegend(gw.World),
		Elevation:   elevation,
		Moisture:    moisture,
		Temperature: temperature,
		WaterMille:  water * 1000 / len(gw.World.Tiles),
		Literal:     fmt.Sprintf("%#v", spec),
	}, errors.Join(errB, errE, errM, errT)
}

// checkSpec reports every value the generators would panic on.
func checkSpec(spec types.WorldGenerationSpec) error {
	var errs []error
	if spec.Width < 10 || spec.Width > maxSize || spec.Height < 10 || spec.Height > maxSize {
		errs = append(errs, fmt.Errorf("width and height must be 10 to %d", maxSize))
	}
	if spec.SeaLevel < 0 || spec.SeaLevel > 1000 {
		errs = append(errs, errors.New("sea level must be 0 to 1000"))
	}
	if max(spec.Temperature.ElevationWeight, 0)+max(spec.Temperature.TemperatureWeight, 0) == 0 {
		errs = append(errs, errors.New("temperature: the elevation and noise weights can't both be 0"))
	}
	errs = append(errs,
		checkLayers("elevation", spec.Elevation),
		checkLayers("moisture", spec.Moisture),
		checkLayers("temperature", spec.Temperature.Layers),
	)
	return errors.Join(errs...)
}

func checkLayers(name string, layers []types.GridLayer) error {
	var errs []error
	weighted := false
	for i, l := range layers {
		if l.Scale < 2 {
			errs = append(errs, fmt.Errorf("%s layer %d: scale must be at least 2", name, i))
		}
		if l.Octaves < 1 {
			errs = append(errs, fmt.Errorf("%s layer %d: octaves must be at least 1", name, i))
		}
		if l.Persistence < 0 || l.Persistence > 1000 {
			errs = append(errs, fmt.Errorf("%s layer %d: persistence must be 0 to 1000", name, i))
		}
		weighted = weighted || l.Weight > 0
	}
	if !weighted {
		errs = append(errs, fmt.Errorf("%s needs a layer with a weight above 0", name))
	}
	return errors.Join(errs...)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Print(err)
	}
}
