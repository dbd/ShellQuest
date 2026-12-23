package world

import "github.com/dbd/ShellQuest/internal/domain/types"

type Tile struct {
	Pos         types.Pos
	Elevation   uint64
	Moisture    uint64
	Temperature uint64
	Biome       types.Biome
}

func (w *World) SetOcean(p types.Pos) {
	w.Tiles[p] = Tile{
		Pos:         p,
		Biome:       types.BiomeOcean,
		Elevation:   0,
		Moisture:    w.Tiles[p].Moisture,
		Temperature: w.Tiles[p].Temperature,
	}
}

func (w *World) SetElevation(p types.Pos, i uint64) {
	t := w.Tiles[p]
	t.Elevation = i
	w.Tiles[p] = t
}

func (w *World) SetMoisture(p types.Pos, i uint64) {
	t := w.Tiles[p]
	t.Moisture = i
	w.Tiles[p] = t
}

func (w *World) SetTemperature(p types.Pos, i uint64) {
	t := w.Tiles[p]
	t.Temperature = i
	w.Tiles[p] = t
}

func (w *World) SetBiome(p types.Pos, i types.Biome) {
	t := w.Tiles[p]
	t.Biome = i
	w.Tiles[p] = t
}
