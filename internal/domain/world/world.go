package world

import "github.com/dbd/ShellQuest/internal/domain/types"

type World struct {
	Width, Height int
	Tiles         map[types.Pos]Tile
	Spaces        []Space
}

func New(width, height int) *World {
	tiles := make(map[types.Pos]Tile)
	for y := range height {
		for x := range width {
			p := types.Pos{X: x, Y: y}
			tiles[p] = Tile{Pos: p, Biome: types.BiomeUnknown}
		}
	}
	return &World{
		Width:  width,
		Height: height,
		Tiles:  tiles,
	}
}
