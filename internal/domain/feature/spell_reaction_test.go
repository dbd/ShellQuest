package feature_test

import (
	"reflect"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TestSpellReaction_ReactionSpec(t *testing.T) {
	r := feature.NewSpellReaction(types.SpellShield)
	spec := r.ReactionSpec()
	if spec.Trigger != types.TriggerHitByAttack || spec.Spell != types.SpellShield || spec.FeatureInstanceID != r.ID() {
		t.Errorf("want Shield's trigger and spell, got %+v", spec)
	}
}

// TestSpellReaction_React_CastsAsChosen: the reaction casts the spell with no
// cost, as the class and at the slot the reactor chose. Shield targets the
// reactor, not the attacker.
func TestSpellReaction_React_CastsAsChosen(t *testing.T) {
	r := feature.NewSpellReaction(types.SpellShield)
	res, err := r.React(&hooks.ReactionCtx{
		ReactorActorID:   1,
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
