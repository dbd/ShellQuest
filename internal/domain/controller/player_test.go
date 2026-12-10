package controller

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
	"github.com/dbd/ShellQuest/internal/testutil/fixtures"
	"github.com/dbd/ShellQuest/internal/trace"
)

// newPlayer is a player controller with the given callbacks; nil ones do
// nothing.
func newPlayer(id types.ActorID, prompt func(*types.PromptCtx), actions, reaction func([]types.ControllerOption)) *PlayerController {
	if prompt == nil {
		prompt = func(*types.PromptCtx) {}
	}
	if actions == nil {
		actions = func([]types.ControllerOption) {}
	}
	if reaction == nil {
		reaction = func([]types.ControllerOption) {}
	}
	return NewPlayer(id, prompt, actions, reaction)
}

func reactCtx(emitted *[]intent.Intent, next func() types.Choice) ControllerCtx {
	return ControllerCtx{
		Sink:       trace.NopSink{},
		Emit:       func(i intent.Intent) { *emitted = append(*emitted, i) },
		Done:       func() {},
		NextChoice: next,
	}
}

func actCtx(emitted *[]intent.Intent, ch types.Choice) ControllerCtx {
	return ControllerCtx{
		Sink:       trace.NopSink{},
		Emit:       func(i intent.Intent) { *emitted = append(*emitted, i) },
		Done:       func() {},
		NextChoice: func() types.Choice { return ch },
	}
}

func TestPlayerController_ID(t *testing.T) {
	c := newPlayer(types.ActorID(7), nil, nil, nil)
	if c.ID() != 7 {
		t.Errorf("expected ID=7, got %d", c.ID())
	}
}

func TestPlayerController_Prompt_DelegatesToCallback(t *testing.T) {
	prompt := types.PromptCtx{
		Title:       "Lucky",
		Description: "Rolled a natural 1, reroll using the lucky feat?",
		Boolean:     true,
	}
	cTrue := newPlayer(1, func(p *types.PromptCtx) { p.Yes = true }, nil, nil)
	cTrue.Prompt(&prompt)
	if !prompt.Yes {
		t.Error("expected Yes=true from true callback")
	}

	cFalse := newPlayer(1, func(p *types.PromptCtx) { p.Yes = false }, nil, nil)
	cFalse.Prompt(&prompt)
	if prompt.Yes {
		t.Error("expected Yes=false from false callback")
	}
}

func TestPlayerController_IsPlayer(t *testing.T) {
	c := newPlayer(1, nil, nil, nil)
	if !c.IsPlayer() {
		t.Error("expected IsPlayer=true for PlayerController")
	}
}

// TestPlayerController_Act: the actor's options are sent before the action,
// then the intent built from the player's choice is emitted.
func TestPlayerController_Act(t *testing.T) {
	sc := newOptionsScene(t, dummies.Actor().Class(types.ClassBarbarian, 1))
	var sent []types.ControllerOption
	c := newPlayer(sc.reactorID, nil, func(opts []types.ControllerOption) { sent = opts }, nil)
	end := optionOfKind(t, Options(sc.turn()), types.OptionEndTurn)
	var emitted []intent.Intent

	if err := c.Act(actCtx(&emitted, types.Choice{Option: end}), sc.turn()); err != nil {
		t.Fatalf("Act: %v", err)
	}
	if _, ok := optionsByName(sent)["Rage"]; !ok {
		t.Errorf("want Rage among the options sent, got %v", sent)
	}
	if len(emitted) != 1 || emitted[0] != intent.Intent(intent.IntentEndTurn{TargetActorID: sc.reactorID}) {
		t.Errorf("want the end turn intent emitted, got %v", emitted)
	}
}

// TestOptions_OptionIDs: every option is numbered, from 1, in the order it is
// listed.
func TestOptions_OptionIDs(t *testing.T) {
	wizard := dummies.Actor().Class(types.ClassWizard, 1).PreparedSpells(types.ClassWizard, types.SpellMagicMissile)
	sc := newOptionsScene(t, wizard)
	opts := Options(sc.turn())
	if len(opts) == 0 {
		t.Fatal("want options listed")
	}
	for i, o := range opts {
		if want := types.OptionID(i + 1); o.ID != want {
			t.Errorf("option %d (%s): want OptionID %d, got %d", i, o.Name, want, o.ID)
		}
	}
}

func optionOfKind(t *testing.T, opts []types.ControllerOption, kind types.OptionKind) types.ControllerOption {
	t.Helper()
	for _, o := range opts {
		if o.Kind == kind {
			return o
		}
	}
	t.Fatalf("no option of kind %d in %v", kind, opts)
	return types.ControllerOption{}
}

// TestPlayerController_Act_FromChoice: each kind of option builds its intent
// from the server's copy of the option and the player's picks. A choice whose
// option is unknown or differs from the copy, or an attack with no target, is
// not emitted.
func TestPlayerController_Act_FromChoice(t *testing.T) {
	dagger, err := items.NewWeapon(*fixtures.TemplateDagger())
	if err != nil {
		t.Fatalf("NewWeapon: %v", err)
	}
	actor := dummies.Actor().Class(types.ClassBarbarian, 1).Class(types.ClassWizard, 1).
		PreparedSpells(types.ClassWizard, types.SpellMagicMissile).Inventory(dagger)
	sc := newOptionsScene(t, actor)
	opts := Options(sc.turn())
	moveOpt := optionOfKind(t, opts, types.OptionMove)
	attackOpt := optionOfKind(t, opts, types.OptionAttack)
	castOpt := optionOfKind(t, opts, types.OptionCast)
	activateOpt := optionOfKind(t, opts, types.OptionActivate)
	equipOpt := optionOfKind(t, opts, types.OptionEquip)
	unequipOpt := optionOfKind(t, opts, types.OptionUnequip)

	c := newPlayer(sc.reactorID, nil, nil, nil)
	act := func(ch types.Choice) []intent.Intent {
		t.Helper()
		var emitted []intent.Intent
		if err := c.Act(actCtx(&emitted, ch), sc.turn()); err != nil {
			t.Fatalf("Act: %v", err)
		}
		return emitted
	}
	pos := types.Pos{X: 2, Y: 1}
	targets := []types.ActorID{sc.moverID}

	built := []struct {
		name   string
		choice types.Choice
		want   intent.Intent
	}{
		{"move", types.Choice{Option: moveOpt, Pos: pos},
			intent.IntentMove{TargetActorID: sc.reactorID, TargetPos: pos}},
		{"attack", types.Choice{Option: attackOpt, Targets: targets},
			intent.IntentAttack{AttackerID: sc.reactorID, DefenderID: sc.moverID, Cost: attackOpt.Cost}},
		{"activate", types.Choice{Option: activateOpt},
			intent.IntentActivate{TargetActorID: sc.reactorID, FeatureInstanceID: activateOpt.FeatureID}},
		{"equip", types.Choice{Option: equipOpt},
			intent.IntentEquip{TargetActorID: sc.reactorID, ItemInstanceID: equipOpt.Item}},
		{"unequip", types.Choice{Option: unequipOpt},
			intent.IntentUnequip{TargetActorID: sc.reactorID, ItemInstanceID: unequipOpt.Item}},
	}
	for _, b := range built {
		if emitted := act(b.choice); len(emitted) != 1 || emitted[0] != b.want {
			t.Errorf("%s: want %+v, got %v", b.name, b.want, emitted)
		}
	}

	emitted := act(types.Choice{Option: castOpt, Targets: targets, Pos: pos, Level: 1})
	if len(emitted) != 1 {
		t.Fatalf("cast: want it emitted, got %v", emitted)
	}
	cast := emitted[0].(intent.IntentCast)
	if cast.Cost != castOpt.Cost || cast.SpellKey != castOpt.Spell || cast.ClassKey != castOpt.Class ||
		cast.CasterID != sc.reactorID || len(cast.TargetIDs) != 1 || cast.TargetIDs[0] != sc.moverID || cast.Pos != pos || cast.SlotLevel != 1 {
		t.Errorf("cast: want the option's cost, spell and class with the picks, got %+v", cast)
	}

	changed := func(o types.ControllerOption, f func(*types.ControllerOption)) types.ControllerOption {
		f(&o)
		return o
	}
	dropped := []struct {
		name   string
		choice types.Choice
	}{
		{"unknown option", types.Choice{Option: types.ControllerOption{ID: types.OptionID(len(opts) + 1), Kind: types.OptionAttack}, Targets: targets}},
		{"different spell", types.Choice{Option: changed(castOpt, func(o *types.ControllerOption) { o.Spell = types.SpellShield })}},
		{"different feature", types.Choice{Option: changed(activateOpt, func(o *types.ControllerOption) { o.FeatureID = types.NewFeatureInstanceID() })}},
		{"different item", types.Choice{Option: changed(equipOpt, func(o *types.ControllerOption) { o.Item = unequipOpt.Item })}},
		{"different name", types.Choice{Option: changed(attackOpt, func(o *types.ControllerOption) { o.Name = "Smite" }), Targets: targets}},
		{"different cost", types.Choice{Option: changed(attackOpt, func(o *types.ControllerOption) { o.Cost = types.CostFree }), Targets: targets}},
		{"attack with no target", types.Choice{Option: attackOpt}},
	}
	for _, d := range dropped {
		if emitted := act(d.choice); len(emitted) != 0 {
			t.Errorf("%s: want nothing emitted, got %v", d.name, emitted)
		}
	}
}

// TestPlayerController_React: the player is sent the options and their choice
// is emitted only when a reaction is available. With none available, or no
// window, they aren't asked and nothing is emitted.
func TestPlayerController_React(t *testing.T) {
	cases := []struct {
		name      string
		used      bool
		event     func(*optionsScene) events.Event
		wantAsked bool
	}{
		{"available", false, func(sc *optionsScene) events.Event { return sc.leave }, true},
		{"reaction used", true, func(sc *optionsScene) events.Event { return sc.leave }, false},
		{"no window", false, func(*optionsScene) events.Event { return events.TurnEnded{} }, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sc := newOptionsScene(t, dummies.Actor())
			if tc.used {
				sc.apply(events.TurnBudgetSpent{ActorID: sc.reactorID, Cost: types.CostReaction})
			}
			var sent []types.ControllerOption
			c := newPlayer(sc.reactorID, nil, nil, func(opts []types.ControllerOption) { sent = opts })
			next := func() types.Choice {
				if !tc.wantAsked {
					t.Fatal("must not wait for input")
				}
				return types.Choice{Option: sent[0]}
			}
			var emitted []intent.Intent

			if err := c.React(reactCtx(&emitted, next), sc.turn(), tc.event(sc)); err != nil {
				t.Fatalf("React: %v", err)
			}
			if asked := sent != nil; asked != tc.wantAsked {
				t.Errorf("asked = %v, want %v", asked, tc.wantAsked)
			}
			want := intent.Intent(intent.IntentReact{ReactorActorID: sc.reactorID, FeatureInstanceID: firstFeature(sent)})
			if tc.wantAsked && (len(emitted) != 1 || emitted[0] != want) {
				t.Errorf("want the reaction chosen emitted, got %v", emitted)
			}
			if !tc.wantAsked && len(emitted) != 0 {
				t.Errorf("want nothing emitted, got %v", emitted)
			}
		})
	}
}

func firstFeature(opts []types.ControllerOption) types.FeatureInstanceID {
	if len(opts) == 0 {
		return types.InvalidFeatureInstanceID
	}
	return opts[0].FeatureID
}

// TestPlayerController_React_FromChoice: a reaction spell is built from the
// server's copy of its option, with the slot level picked. A choice with no
// option declines; an unknown or changed option is dropped.
func TestPlayerController_React_FromChoice(t *testing.T) {
	wizard := dummies.Actor().Class(types.ClassWizard, 1).
		PreparedSpells(types.ClassWizard, types.SpellShield).SpellSlots([10]int{1: 1})
	sc := newOptionsScene(t, wizard)
	hit := events.Attack{AttackerID: sc.moverID, DefenderID: sc.reactorID, Roll: types.RollOutcome{Success: true}}
	opts := ReactionOptions(sc.turn(), hit)
	shield := optionOfKind(t, opts, types.OptionReact)
	if shield.Spell != types.SpellShield {
		t.Fatalf("want the Shield option first, got %+v", opts)
	}

	c := newPlayer(sc.reactorID, nil, nil, nil)
	react := func(ch types.Choice) []intent.Intent {
		t.Helper()
		var emitted []intent.Intent
		if err := c.React(reactCtx(&emitted, func() types.Choice { return ch }), sc.turn(), hit); err != nil {
			t.Fatalf("React: %v", err)
		}
		return emitted
	}

	emitted := react(types.Choice{Option: shield, Level: 1})
	want := intent.Intent(intent.IntentReact{
		ReactorActorID:    sc.reactorID,
		FeatureInstanceID: shield.FeatureID,
		SpellKey:          types.SpellShield,
		ClassKey:          types.ClassWizard,
		SlotLevel:         1,
	})
	if len(emitted) != 1 || emitted[0] != want {
		t.Errorf("want %+v, got %v", want, emitted)
	}

	changed := shield
	changed.Class = types.ClassFighter
	for name, ch := range map[string]types.Choice{
		"decline":         {},
		"unknown option":  {Option: types.ControllerOption{ID: types.OptionID(len(opts) + 1), Kind: types.OptionReact}},
		"different class": {Option: changed, Level: 1},
	} {
		if emitted := react(ch); len(emitted) != 0 {
			t.Errorf("%s: want nothing emitted, got %v", name, emitted)
		}
	}
}
