package effects

import (
	"reflect"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/items/armor"
	"github.com/dbd/ShellQuest/internal/domain/items/weapon"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
)

func newRaging() *Raging {
	return NewRaging(feature.Ctx{ClassKey: types.ClassBarbarian}).(*Raging)
}

func TestRaging_BasicAccessors(t *testing.T) {
	r := newRaging()
	if r.Type() != types.FeatureRaging {
		t.Errorf("type: expected FeatureRaging, got %v", r.Type())
	}
	if r.ID() == 0 {
		t.Error("ID: expected non-zero")
	}
	if r.Name() != "Raging" {
		t.Errorf("name: expected Raging, got %q", r.Name())
	}
	if r.ClassKey() != types.ClassBarbarian {
		t.Errorf("class key: expected ClassBarbarian, got %v", r.ClassKey())
	}
}

func TestRaging_NewIsExtended(t *testing.T) {
	r := newRaging()
	if !r.extended {
		t.Error("a new Raging must start extended so it survives the turn it starts on")
	}
	if res := r.Dispel(&hooks.TurnCtx{}); res.FeatureInstanceID != types.InvalidFeatureInstanceID {
		t.Errorf("dispel: expected empty result for a new Rage, got %+v", res)
	}
}

func TestRaging_Dispel(t *testing.T) {
	cases := []struct {
		name     string
		extended bool
		want     bool
	}{
		{"extended keeps rage", true, false},
		{"not extended ends rage", false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRaging()
			r.extended = tc.extended
			res := r.Dispel(&hooks.TurnCtx{UsedAttack: true})
			if got := res.FeatureInstanceID == r.ID(); got != tc.want {
				t.Fatalf("dispel = %+v, want dispel %v", res, tc.want)
			}
			if tc.want && res.Reason == "" {
				t.Error("dispel: expected non-empty Reason")
			}
		})
	}
}

func heavyArmor(t *testing.T) items.Armor {
	t.Helper()
	a, err := items.NewArmor(*armor.TemplatePlate())
	if err != nil {
		t.Fatalf("NewArmor: %v", err)
	}
	return a
}

func lightArmor(t *testing.T) items.Armor {
	t.Helper()
	a, err := items.NewArmor(*armor.TemplateLeather())
	if err != nil {
		t.Fatalf("NewArmor: %v", err)
	}
	return a
}

func TestRaging_OnEvent(t *testing.T) {
	const owner, other = types.ActorID(1), types.ActorID(2)
	heavy, light := heavyArmor(t), lightArmor(t)
	dagger, err := items.NewWeapon(*weapon.TemplateDagger())
	if err != nil {
		t.Fatalf("NewWeapon: %v", err)
	}
	cases := []struct {
		name         string
		start        bool
		event        events.Event
		wantExtended bool
		wantExpire   bool
	}{
		{"own turn start clears", true, events.TurnStarted{ActorID: owner}, false, false},
		{"other turn start ignored", true, events.TurnStarted{ActorID: other}, true, false},
		{"own attack extends", false, events.Attack{AttackerID: owner, DefenderID: other}, true, false},
		{"attack on owner ignored", false, events.Attack{AttackerID: other, DefenderID: owner}, false, false},
		{"own heavy armor expires", true, events.EquipItem{TargetID: owner, Item: heavy}, true, true},
		{"own light armor ignored", true, events.EquipItem{TargetID: owner, Item: light}, true, false},
		{"own weapon ignored", true, events.EquipItem{TargetID: owner, Item: dagger}, true, false},
		{"own nil item ignored", true, events.EquipItem{TargetID: owner}, true, false},
		{"other actor heavy armor ignored", true, events.EquipItem{TargetID: other, Item: heavy}, true, false},
		{"unrelated event ignored", false, events.TurnEnded{ActorID: owner}, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRaging()
			r.extended = tc.start
			o := &testutil.Actor{ActorID: owner}

			got := r.OnEvent(&hooks.EventCtx{Event: tc.event, Owner: o})

			if r.extended != tc.wantExtended {
				t.Errorf("extended = %v, want %v", r.extended, tc.wantExtended)
			}
			if !tc.wantExpire {
				if len(got) != 0 {
					t.Errorf("events = %v, want none", got)
				}
				return
			}
			want := []events.Event{events.ExpireEffect{
				TargetID:         owner,
				SpawnedFeatureID: r.ID(),
				Reason:           "donned heavy armor",
			}}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("events = %v, want %v", got, want)
			}
		})
	}
}

func TestRaging_ActivationSpec(t *testing.T) {
	r := newRaging()
	spec := r.ActivationSpec(&testutil.Actor{ActorID: 1})
	if spec.Key != r.ID() {
		t.Errorf("Key = %v, want %v", spec.Key, r.ID())
	}
	if spec.Name != "Extend Rage" {
		t.Errorf("Name = %q, want Extend Rage", spec.Name)
	}
	if spec.Cost != types.CostBonusAction {
		t.Errorf("Cost = %v, want CostBonusAction", spec.Cost)
	}
}

func TestRaging_CanActivate(t *testing.T) {
	r := newRaging()
	ctx := &hooks.ActivationCtx{Actor: &testutil.Actor{ActorID: 1}}
	if err := r.CanActivate(ctx); err == nil {
		t.Error("expected error while already extended this turn")
	}
	r.extended = false
	if err := r.CanActivate(ctx); err != nil {
		t.Errorf("expected extension to be available, got %v", err)
	}
}

func TestRaging_ActivateAndUse(t *testing.T) {
	r := newRaging()
	r.extended = false
	res, err := r.Activate(&hooks.ActivationCtx{Actor: &testutil.Actor{ActorID: 1}})
	if err != nil {
		t.Fatalf("Activate: %v", err)
	}
	if res.Cost != types.CostBonusAction {
		t.Errorf("Cost = %v, want CostBonusAction", res.Cost)
	}
	if len(res.ApplyEffects) != 0 {
		t.Errorf("ApplyEffects = %v, want none", res.ApplyEffects)
	}
	if r.extended {
		t.Error("Activate must not extend; Use does, from the reducer")
	}
	r.Use(&hooks.UseCtx{Actor: &testutil.Actor{ActorID: 1}})
	if !r.extended {
		t.Error("Use must extend Rage")
	}
}

func TestRaging_ToParams_Extended(t *testing.T) {
	for _, extended := range []bool{true, false} {
		r := newRaging()
		r.extended = extended
		params := make(map[string]any)
		for k, p := range r.ToParams() {
			params[k] = p.Get()
		}

		reg := feature.NewRegistry()
		if err := RegisterAll(reg); err != nil {
			t.Fatalf("RegisterAll: %v", err)
		}
		f, err := reg.NewWithParams(types.FeatureRaging, params, feature.Ctx{})
		if err != nil {
			t.Fatalf("NewWithParams: %v", err)
		}
		got := f.(*Raging)
		if got.extended != extended {
			t.Errorf("restored extended = %v, want %v", got.extended, extended)
		}
		if got.ID() != r.ID() {
			t.Errorf("restored ID = %v, want %v", got.ID(), r.ID())
		}
	}
}

func TestRaging_ModifyIncomingDamage_Physical(t *testing.T) {
	cases := []struct {
		name       string
		dmgType    types.DamageType
		initial    int
		wantDamage int
	}{
		{"bludgeoning", types.DamageBludgeoning, 10, 5},
		{"piercing", types.DamagePiercing, 8, 4},
		{"slashing", types.DamageSlashing, 6, 3},
		{"fire (no halving)", types.DamageFire, 10, 10},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRaging()
			ctx := &hooks.DamageCtx{
				DamageType:   tc.dmgType,
				ActualDamage: tc.initial,
			}
			if err := r.ModifyIncomingDamage(ctx); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if ctx.ActualDamage != tc.wantDamage {
				t.Errorf("damage: expected %d, got %d", tc.wantDamage, ctx.Damage)
			}
		})
	}
}

func TestRaging_ModifyAttackDamage(t *testing.T) {
	cases := []struct {
		name       string
		level      int
		initial    int
		wantDamage int
	}{
		{"level 1 (+2)", 1, 0, 2},
		{"level 8 (+2)", 8, 0, 2},
		{"level 9 (+3)", 9, 0, 3},
		{"level 16 (+4)", 16, 0, 4},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRaging()
			attacker := &testutil.Actor{
				ActorID: 1,
				Classes: map[types.ClassKey]int{types.ClassBarbarian: tc.level},
			}
			ctx := &hooks.DamageCtx{
				Attacker: attacker,
				Damage:   tc.initial,
			}
			if err := r.ModifyAttackingDamage(ctx); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if ctx.Damage != tc.wantDamage {
				t.Errorf("level %d: expected damage %d, got %d", tc.level, tc.wantDamage, ctx.Damage)
			}
		})
	}
}

func TestRaging_RegisterAll(t *testing.T) {
	reg := feature.NewRegistry()
	if err := RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	f, err := reg.NewWithParams(types.FeatureRaging, nil, feature.Ctx{})
	if err != nil {
		t.Fatalf("NewWithParams: %v", err)
	}
	if f.Type() != types.FeatureRaging {
		t.Errorf("expected FeatureRaging, got %v", f.Type())
	}
}

func TestRaging_RegisterAll_DuplicateReturnsError(t *testing.T) {
	reg := feature.NewRegistry()
	_ = RegisterAll(reg)
	// second registration should fail (duplicate key)
	if err := RegisterAll(reg); err == nil {
		t.Error("expected error on duplicate RegisterAll")
	}
}
