package targeting_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/targeting"
)

func TestFilter_Allows(t *testing.T) {
	data := []struct {
		filter   targeting.Filter
		relation targeting.Relation
		out      bool
	}{
		{targeting.FilterSelf, targeting.RelationSelf, true},
		{targeting.FilterFriendly, targeting.RelationFriendly, true},
		{targeting.FilterHostile, targeting.RelationHostile, true},
		{targeting.FilterNeutral, targeting.RelationNeutral, true},
		{targeting.FilterSelf, targeting.RelationHostile, false},
		{targeting.FilterHostile, targeting.RelationSelf, false},
		{targeting.FilterAny, targeting.RelationSelf, true},
		{targeting.FilterAny, targeting.RelationHostile, true},
		{targeting.FilterAny, targeting.RelationFriendly, true},
		{targeting.FilterAny, targeting.RelationNeutral, true},
		{targeting.FilterAny, targeting.RelationUnknown, false}, // hits default
	}
	for _, d := range data {
		if got := d.filter.Allows(d.relation); got != d.out {
			t.Errorf("Filter(%d).Allows(%d): expected %t, got %t", d.filter, d.relation, d.out, got)
		}
	}
}

func TestFilter_AllowsDead(t *testing.T) {
	data := []struct {
		filter targeting.Filter
		out    bool
	}{
		{targeting.FilterDead, true},
		{targeting.FilterHostile, false},
		{targeting.FilterAny | targeting.FilterDead, true},
	}
	for _, d := range data {
		if got := d.filter.AllowsDead(); got != d.out {
			t.Errorf("Filter(%d).AllowsDead(): expected %t, got %t", d.filter, d.out, got)
		}
	}
}
