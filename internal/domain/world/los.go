package world

import (
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

func (w *World) HasLineOfSight(from, to types.Pos) bool {
	if !w.InBounds(from) || !w.InBounds(to) {
		return false
	}

	path := from.Path(to)
	return !slices.ContainsFunc(path, w.IsOpaque)
}
