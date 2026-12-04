package area

import (
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

func (ar *Area) HasLineOfSight(from, to types.Pos) bool {
	if !ar.InBounds(from) || !ar.InBounds(to) {
		return false
	}

	path := from.Path(to)
	return !slices.ContainsFunc(path, ar.IsOpaque)
}
