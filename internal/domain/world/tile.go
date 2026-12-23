package world

import "github.com/dbd/ShellQuest/internal/domain/types"

type Tile struct {
	Pos         types.Pos
	Elevation   uint64
	Moisture    uint64
	Temperature uint64
	Biome       types.Biome
}
