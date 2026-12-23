package world

import "github.com/dbd/ShellQuest/internal/domain/types"

type World struct {
	Width, Height int
	Tiles         map[types.Pos]Tile
}
