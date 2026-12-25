package grid

import (
	"cmp"
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

func Percentile[T cmp.Ordered](g *types.Grid[T], p int) T {
	s := g.CellSlice()
	slices.Sort(s)
	i := min(len(s)*p/1000, len(s)-1)
	return s[i]
}
