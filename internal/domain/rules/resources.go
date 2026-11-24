package rules

import "github.com/dbd/ShellQuest/internal/domain/types"

var resourceCapacity = map[types.ResourceKey][21]int{
	types.ResourceRage:        {0, 2, 2, 3, 3, 3, 4, 4, 4, 4, 4, 4, 5, 5, 5, 5, 5, 6, 6, 6, 6},
	types.ResourceSecondWind:  {0, 2, 2, 3, 3, 3, 3, 3, 3, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4},
	types.ResourceActionSurge: {0, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 2, 2, 2, 2},
}

// ResourceCapacity returns the number of uses of a class resource at the given
// class level. Unknown resources and out-of-range levels return 0.
func ResourceCapacity(rk types.ResourceKey, level int) int {
	table, ok := resourceCapacity[rk]
	if !ok || level < 0 || level >= len(table) {
		return 0
	}
	return table[level]
}
