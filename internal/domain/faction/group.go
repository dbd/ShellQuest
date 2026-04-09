package faction

import (
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

type Group interface {
	Key() types.GroupKey
	Name() string
	IsHostileTo(groups []Group) bool
}

type group struct {
	key       types.GroupKey
	name      string
	hostileTo []types.GroupKey
}

func (g group) Key() types.GroupKey { return g.key }
func (g group) Name() string        { return g.name }
func (g group) IsHostileTo(groups []Group) bool {
	for _, gg := range groups {
		if slices.Contains(g.hostileTo, gg.Key()) {
			return true
		}
	}
	return false
}

func New(key types.GroupKey, name string, hostileTo ...types.GroupKey) Group {
	return group{
		key:       key,
		name:      name,
		hostileTo: hostileTo,
	}
}
