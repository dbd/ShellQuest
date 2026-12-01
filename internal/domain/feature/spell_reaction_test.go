package feature_test

import (
	"reflect"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
)

// TestSpellReaction_React_CastsAsChosen: the reaction casts the spell with no
// cost, as the class and at the slot the reactor chose. Shield targets the
// reactor, not the attacker.
func TestSpellReaction_React_CastsAsChosen(t *testing.T) {
	r := feature.NewSpellReaction(feature.Ctx{})
	res, err := r.React(&hooks.ReactionCtx{
		ReactorActorID:   1,
		SpellKey:         types.SpellShield,
		InitiatorActorID: 2,
		ClassKey:         types.ClassWizard,
		SlotLevel:        2,
	})
	if err != nil {
		t.Fatalf("React: %v", err)
	}
	want := []intent.Intent{intent.IntentCast{
		CasterID:  1,
		TargetIDs: []types.ActorID{1},
		SpellKey:  types.SpellShield,
		ClassKey:  types.ClassWizard,
		SlotLevel: 2,
	}}
	if !reflect.DeepEqual(res.Next, want) {
		t.Errorf("want %+v, got %+v", want, res.Next)
	}
}

func TestSpellReaction_Eligibility(t *testing.T) {
	fac, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name     string
		prepared []types.SpellKey
		slots    [10]int
		spent    bool
		hit      bool
		want     bool
	}{
		{name: "prepared Shield", prepared: []types.SpellKey{types.SpellShield}, slots: [10]int{1: 1}, hit: true, want: true},
		{name: "spent reaction", prepared: []types.SpellKey{types.SpellShield}, slots: [10]int{1: 1}, spent: true, hit: true},
		{name: "no prepared spells", slots: [10]int{1: 1}, hit: true},
		{name: "action spell", prepared: []types.SpellKey{types.SpellFireBolt}, slots: [10]int{1: 1}, hit: true},
		{name: "no slot", prepared: []types.SpellKey{types.SpellShield}, hit: true},
		{name: "wrong event", prepared: []types.SpellKey{types.SpellShield}, slots: [10]int{1: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actor, err := dummies.Actor().HP(20).Class(types.ClassWizard, 1).
				PreparedSpells(types.ClassWizard, tc.prepared...).SpellSlots(tc.slots).
				Budget(types.TurnBudget{ReactionUsed: tc.spent}).Build(fac)
			if err != nil {
				t.Fatal(err)
			}
			ctx := &hooks.ReactionCtx{Reactor: actor, ReactorActorID: actor.ID(), Event: events.TurnEnded{}}
			if tc.hit {
				ctx.Event = events.Attack{DefenderID: actor.ID(), Roll: types.RollOutcome{Success: true}}
				ctx.Roll = types.RollOutcome{Success: true}
			}
			r := feature.NewSpellReaction(feature.Ctx{})
			available := false
			for _, spec := range r.ReactionSpecs(ctx) {
				triggered, err := rules.ReactionEligibility(actor, r, spec, ctx)
				if triggered && err == nil {
					available = true
				}
			}
			if available != tc.want {
				t.Errorf("available = %v, want %v", available, tc.want)
			}
		})
	}
}
