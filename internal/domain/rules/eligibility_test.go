package rules

import (
	"errors"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
)

// preparedReactor is a reactor with the given spells prepared.
type preparedReactor struct {
	*testutil.Actor
	prepared []types.SpellKey
}

func (r preparedReactor) PreparedSpells() []types.SpellKey { return r.prepared }

// stubReaction is a reaction with a fixed spec and CanReact.
type stubReaction struct {
	testutil.StubFeature
	spec      hooks.ReactionSpec
	canErr    error
	canCalled bool
}

func (s *stubReaction) ReactionSpecs(*hooks.ReactionCtx) []hooks.ReactionSpec {
	return []hooks.ReactionSpec{s.spec}
}
func (s *stubReaction) CanReact(*hooks.ReactionCtx) error {
	s.canCalled = true
	return s.canErr
}
func (s *stubReaction) React(*hooks.ReactionCtx) (hooks.ReactionResult, error) {
	return hooks.ReactionResult{}, nil
}

// TestReactionEligibility: the reactor took damage. A reaction whose trigger
// doesn't match, or whose spell isn't prepared, isn't relevant. Otherwise the
// first unmet requirement is the reason: the reaction budget, the spell's
// slot, then the feature's own CanReact.
func TestReactionEligibility(t *testing.T) {
	rctx := &hooks.ReactionCtx{Event: events.DealDamage{AttackerID: 2, DefenderID: 1}, ReactorActorID: 1}
	refused := errors.New("refused")
	cases := []struct {
		name          string
		trigger       types.ReactionTrigger
		spell         types.SpellKey
		prepared      []types.SpellKey
		slots         [10]int
		budget        types.TurnBudget
		canErr        error
		wantTriggered bool
		wantErr       string
	}{
		{name: "available", trigger: types.TriggerTookDamage, wantTriggered: true},
		{name: "trigger doesn't match", trigger: types.TriggerHitByAttack},
		{name: "spell not prepared", trigger: types.TriggerTookDamage, spell: types.SpellShield, slots: [10]int{1: 1}},
		{name: "action used, reaction free", trigger: types.TriggerTookDamage, budget: types.TurnBudget{ActionsUsed: []types.ActionType{types.ActionAttack}}, wantTriggered: true},
		{name: "reaction used", trigger: types.TriggerTookDamage, budget: types.TurnBudget{ReactionUsed: true}, wantTriggered: true, wantErr: "reaction already used"},
		{name: "spell with a slot", trigger: types.TriggerTookDamage, spell: types.SpellShield, prepared: []types.SpellKey{types.SpellShield}, slots: [10]int{2: 1}, wantTriggered: true},
		{name: "no slot", trigger: types.TriggerTookDamage, spell: types.SpellShield, prepared: []types.SpellKey{types.SpellShield}, wantTriggered: true, wantErr: "no spell slot of level 1 or higher"},
		{name: "CanReact refuses", trigger: types.TriggerTookDamage, canErr: refused, wantTriggered: true, wantErr: "refused"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := actor(types.Stats{}, 30, tc.budget)
			a.SpellSlots = tc.slots
			h := &stubReaction{
				spec:   hooks.ReactionSpec{Trigger: tc.trigger, Spell: tc.spell},
				canErr: tc.canErr,
			}

			triggered, err := ReactionEligibility(preparedReactor{a, tc.prepared}, h, h.spec, rctx)

			if triggered != tc.wantTriggered {
				t.Errorf("triggered = %v, want %v", triggered, tc.wantTriggered)
			}
			var got string
			if err != nil {
				got = err.Error()
			}
			if got != tc.wantErr {
				t.Errorf("err = %q, want %q", got, tc.wantErr)
			}
			wantHook := tc.wantTriggered && (tc.wantErr == "" || tc.canErr != nil)
			if h.canCalled != wantHook {
				t.Errorf("CanReact called = %v, want %v", h.canCalled, wantHook)
			}
		})
	}
}
