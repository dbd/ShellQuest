package targeting

import (
	"testing"
)

func TestFilter_Allows(t *testing.T) {
	data := []struct {
		filter   Filter
		relation Relation
		out      bool
	}{
		{FilterSelf, RelationSelf, true},
		{FilterFriendly, RelationFriendly, true},
		{FilterHostile, RelationHostile, true},
		{FilterNeutral, RelationNeutral, true},
		{FilterSelf, RelationHostile, false},
		{FilterHostile, RelationSelf, false},
		{FilterAny, RelationSelf, true},
		{FilterAny, RelationHostile, true},
		{FilterAny, RelationFriendly, true},
		{FilterAny, RelationNeutral, true},
		{FilterAny, RelationUnknown, false}, // hits default
	}
	for _, d := range data {
		if got := d.filter.Allows(d.relation); got != d.out {
			t.Errorf("Filter(%d).Allows(%d): expected %t, got %t", d.filter, d.relation, d.out, got)
		}
	}
}

func TestFilter_AllowsDead(t *testing.T) {
	data := []struct {
		filter Filter
		out    bool
	}{
		{FilterDead, true},
		{FilterHostile, false},
		{FilterAny | FilterDead, true},
	}
	for _, d := range data {
		if got := d.filter.AllowsDead(); got != d.out {
			t.Errorf("Filter(%d).AllowsDead(): expected %t, got %t", d.filter, d.out, got)
		}
	}
}
