package intent

import (
	"reflect"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TestIntentNames(t *testing.T) {
	data := []struct {
		i   Intent
		out string
	}{
		{IntentEffect{}, "IntentEffect"},
		{IntentFeatureGrant{}, "IntentFeatureGrant"},
		{IntentLevelUp{}, "IntentLevelUp"},
		{IntentAttack{}, "IntentAttack"},
		{IntentSpellAttack{}, "IntentSpellAttack"},
		{IntentAttackRoll{}, "IntentAttackRoll"},
		{IntentActivate{}, "IntentActivate"},
		{IntentEquip{}, "IntentEquip"},
		{IntentUnequip{}, "IntentUnequip"},
		{IntentDisposeItem{}, "IntentDisposeItem"},
		{IntentGrantItem{}, "IntentGrantItem"},
		{IntentMove{}, "IntentMove"},
		{IntentReact{}, "IntentReact"},
		{IntentEndTurn{}, "IntentEndTurn"},
		{IntentStartTurn{}, "IntentStartTurn"},
		{IntentPromptResponse{}, "IntentPromptResponse"},
		{IntentCast{}, "IntentCast"},
		{IntentHeal{}, "IntentHeal"},
	}
	for _, d := range data {
		if got := d.i.Name(); got != d.out {
			t.Errorf("expected %q, got %q", d.out, got)
		}
	}
}

// TestOrigins: a controller sends actions and reactions; game starts turns;
// everything a resolver schedules is internal.
func TestOrigins(t *testing.T) {
	data := []struct {
		i    Intent
		want Origin
	}{
		{IntentAttack{}, OriginController},
		{IntentActivate{}, OriginController},
		{IntentEquip{}, OriginController},
		{IntentUnequip{}, OriginController},
		{IntentDisposeItem{}, OriginController},
		{IntentMove{}, OriginController},
		{IntentEndTurn{}, OriginController},
		{IntentCast{}, OriginController},
		{IntentPromptResponse{}, OriginController},
		{IntentReact{}, OriginReaction},
		{IntentStartTurn{}, OriginGame},
		{IntentSpellAttack{}, OriginInternal},
		{IntentAttackRoll{}, OriginInternal},
		{IntentEffect{}, OriginInternal},
		{IntentFeatureGrant{}, OriginInternal},
		{IntentGrantItem{}, OriginInternal},
		{IntentLevelUp{}, OriginInternal},
		{IntentHeal{}, OriginInternal},
	}
	for _, d := range data {
		if got := d.i.Origin(); got != d.want {
			t.Errorf("%s: want origin %d, got %d", d.i.Name(), d.want, got)
		}
	}
}

// TestWithActor_ReturnsPinnedCopy: WithActor sets the acting actor on a copy
// and leaves the original and the other fields alone.
func TestWithActor_ReturnsPinnedCopy(t *testing.T) {
	orig := IntentAttack{AttackerID: 1, DefenderID: 2, Cost: []types.ActionCost{types.CostAction}}
	got := orig.WithActor(9)
	want := IntentAttack{AttackerID: 9, DefenderID: 2, Cost: []types.ActionCost{types.CostAction}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("want %+v, got %+v", want, got)
	}
	if orig.AttackerID != 1 {
		t.Errorf("original changed: %+v", orig)
	}

	pinned := map[string]struct {
		i   Intent
		get func(Intent) types.ActorID
	}{
		"cast":     {IntentCast{CasterID: 1}, func(i Intent) types.ActorID { return i.(IntentCast).CasterID }},
		"react":    {IntentReact{ReactorActorID: 1}, func(i Intent) types.ActorID { return i.(IntentReact).ReactorActorID }},
		"move":     {IntentMove{TargetActorID: 1}, func(i Intent) types.ActorID { return i.(IntentMove).TargetActorID }},
		"end turn": {IntentEndTurn{TargetActorID: 1}, func(i Intent) types.ActorID { return i.(IntentEndTurn).TargetActorID }},
		"activate": {IntentActivate{TargetActorID: 1}, func(i Intent) types.ActorID { return i.(IntentActivate).TargetActorID }},
	}
	for name, p := range pinned {
		if got := p.get(p.i.WithActor(9)); got != 9 {
			t.Errorf("%s: want actor 9, got %d", name, got)
		}
	}
}
