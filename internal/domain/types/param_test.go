package types

import "testing"

func TestFlattenParams(t *testing.T) {
	v := 0
	p := Params{
		"count": {
			Default: 0,
			Hint:    HintInt,
			Get:     func() any { return v },
			Set:     func(a any) { v = a.(int) },
		},
	}
	p["count"].Set(42)
	flat := FlattenParams(p)
	if flat["count"] != 42 {
		t.Errorf("FlattenParams: expected 42, got %v", flat["count"])
	}
}

func TestApplyParams_String(t *testing.T) {
	var got string
	p := Params{"name": {Default: "default", Hint: HintString, Get: func() any { return got }, Set: func(v any) { got = v.(string) }}}
	ApplyParams(p, map[string]any{"name": "hero"})
	if got != "hero" {
		t.Errorf("HintString: expected 'hero', got %q", got)
	}
}

func TestApplyParams_String_NilParams(t *testing.T) {
	var got string
	p := Params{"name": {Default: "default", Hint: HintString, Get: func() any { return got }, Set: func(v any) { got = v.(string) }}}
	ApplyParams(p, nil)
	if got != "default" {
		t.Errorf("HintString nil: expected 'default', got %q", got)
	}
}

func TestApplyParams_Int(t *testing.T) {
	var got int
	p := Params{"n": {Default: 0, Hint: HintInt, Get: func() any { return got }, Set: func(v any) { got = v.(int) }}}
	ApplyParams(p, map[string]any{"n": 7})
	if got != 7 {
		t.Errorf("HintInt: expected 7, got %d", got)
	}
}

func TestApplyParams_Int_NilParams(t *testing.T) {
	var got int
	p := Params{"n": {Default: 5, Hint: HintInt, Get: func() any { return got }, Set: func(v any) { got = v.(int) }}}
	ApplyParams(p, nil)
	if got != 5 {
		t.Errorf("HintInt nil: expected 5, got %d", got)
	}
}

func TestApplyParams_ID(t *testing.T) {
	var got uint64
	p := Params{"id": {Default: uint64(0), Hint: HintID, Get: func() any { return got }, Set: func(v any) { got = v.(uint64) }}}
	ApplyParams(p, map[string]any{"id": uint64(99)})
	if got != 99 {
		t.Errorf("HintID: expected 99, got %d", got)
	}
}

func TestApplyParams_ID_NilParams(t *testing.T) {
	var got uint64
	p := Params{"id": {Default: uint64(3), Hint: HintID, Get: func() any { return got }, Set: func(v any) { got = v.(uint64) }}}
	ApplyParams(p, nil)
	if got != 3 {
		t.Errorf("HintID nil: expected 3, got %d", got)
	}
}

func TestApplyParams_IDs(t *testing.T) {
	var got []uint64
	p := Params{"ids": {Default: []uint64{}, Hint: HintIDs, Get: func() any { return got }, Set: func(v any) { got = v.([]uint64) }}}
	ApplyParams(p, map[string]any{"ids": []uint64{1, 2, 3}})
	if len(got) != 3 {
		t.Errorf("HintIDs: expected 3 elements, got %d", len(got))
	}
}

func TestApplyParams_IDs_NilParams(t *testing.T) {
	var got []uint64
	p := Params{"ids": {Default: []uint64{9}, Hint: HintIDs, Get: func() any { return got }, Set: func(v any) { got = v.([]uint64) }}}
	ApplyParams(p, nil)
	if len(got) != 1 || got[0] != 9 {
		t.Errorf("HintIDs nil: expected [9], got %v", got)
	}
}

func TestApplyParams_Bool(t *testing.T) {
	var got bool
	p := Params{"flag": {Default: false, Hint: HintBool, Get: func() any { return got }, Set: func(v any) { got = v.(bool) }}}
	ApplyParams(p, map[string]any{"flag": true})
	if !got {
		t.Error("HintBool: expected true")
	}
}

func TestApplyParams_Bool_NilParams(t *testing.T) {
	var got bool
	p := Params{"flag": {Default: true, Hint: HintBool, Get: func() any { return got }, Set: func(v any) { got = v.(bool) }}}
	ApplyParams(p, nil)
	if !got {
		t.Error("HintBool nil: expected true (default)")
	}
}

func TestApplyParams_Stats(t *testing.T) {
	var got Stats
	p := Params{"stats": {Default: Stats{}, Hint: HintStats, Get: func() any { return got }, Set: func(v any) { got = v.(Stats) }}}
	ApplyParams(p, map[string]any{"stats": Stats{Str: 18}})
	if got.Str != 18 {
		t.Errorf("HintStats: expected Str=18, got %d", got.Str)
	}
}

func TestApplyParams_Stats_NilParams(t *testing.T) {
	var got Stats
	p := Params{"stats": {Default: Stats{Str: 10}, Hint: HintStats, Get: func() any { return got }, Set: func(v any) { got = v.(Stats) }}}
	ApplyParams(p, nil)
	if got.Str != 10 {
		t.Errorf("HintStats nil: expected Str=10, got %d", got.Str)
	}
}

func TestApplyParams_Tags(t *testing.T) {
	var got Tags
	p := Params{"tags": {Default: Tags{}, Hint: HintTags, Get: func() any { return got }, Set: func(v any) { got = v.(Tags) }}}
	ApplyParams(p, map[string]any{"tags": []string{}})
	// Just verify no panic — Tags may be empty.
	_ = got
}

func TestApplyParams_Tags_NilParams(t *testing.T) {
	var got Tags
	p := Params{"tags": {Default: Tags{}, Hint: HintTags, Get: func() any { return got }, Set: func(v any) { got = v.(Tags) }}}
	ApplyParams(p, nil)
	_ = got
}

func TestApplyParams_ItemTemplate(t *testing.T) {
	base := ItemTemplate{Key: "base"}
	cases := []struct {
		name   string
		params map[string]any
		want   ItemKey
	}{
		{"saved template replaces it", map[string]any{"spec": ItemTemplate{Key: "saved"}}, "saved"},
		{"missing keeps it", map[string]any{}, "base"},
		{"nil params keeps it", nil, "base"},
		{"wrong type keeps it", map[string]any{"spec": "x"}, "base"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := base
			p := Params{"spec": {Hint: HintItemTemplate, Get: func() any { return got }, Set: func(v any) { got = v.(ItemTemplate) }}}
			ApplyParams(p, tc.params)
			if got.Key != tc.want {
				t.Errorf("template key = %q, want %q", got.Key, tc.want)
			}
		})
	}
}

func TestApplyParams_Groups(t *testing.T) {
	var got []GroupKey
	p := Params{"groups": {Default: []GroupKey{}, Hint: HintGroups, Get: func() any { return got }, Set: func(v any) { got = v.([]GroupKey) }}}
	ApplyParams(p, map[string]any{"groups": []string{"group.goblin"}})
	if len(got) != 1 || got[0] != "group.goblin" {
		t.Errorf("expected [group.goblin], got %v", got)
	}
}

func TestApplyParams_Groups_NilParams(t *testing.T) {
	var got []GroupKey
	def := []GroupKey{}
	p := Params{"groups": {Default: def, Hint: HintGroups, Get: func() any { return got }, Set: func(v any) { got = v.([]GroupKey) }}}
	ApplyParams(p, nil)
	_ = got
}

func TestApplyParams_ClassMap(t *testing.T) {
	var got map[ClassKey]ClassProgress
	p := Params{"classes": {Default: map[ClassKey]ClassProgress{}, Hint: HintClassMap, Get: func() any { return got }, Set: func(v any) { got = v.(map[ClassKey]ClassProgress) }}}
	input := map[ClassKey]ClassProgress{ClassBarbarian: {Class: ClassBarbarian, Level: 3}}
	ApplyParams(p, map[string]any{"classes": input})
	if got[ClassBarbarian].Level != 3 {
		t.Errorf("HintClassMap: expected Barbarian level 3, got %d", got[ClassBarbarian].Level)
	}
}

func TestApplyParams_ClassMap_NilParams(t *testing.T) {
	var got map[ClassKey]ClassProgress
	p := Params{"classes": {Default: map[ClassKey]ClassProgress{}, Hint: HintClassMap, Get: func() any { return got }, Set: func(v any) { got = v.(map[ClassKey]ClassProgress) }}}
	ApplyParams(p, nil)
	_ = got
}

func TestApplyParams_SpellSlotState(t *testing.T) {
	var got SpellSlotState
	p := Params{"slots": {Default: SpellSlotState{}, Hint: HintSpellSlotState, Get: func() any { return got }, Set: func(v any) { got = v.(SpellSlotState) }}}
	ApplyParams(p, map[string]any{"slots": SpellSlotState{}})
	_ = got
}

func TestApplyParams_SpellSlotState_NilParams(t *testing.T) {
	var got SpellSlotState
	p := Params{"slots": {Default: SpellSlotState{}, Hint: HintSpellSlotState, Get: func() any { return got }, Set: func(v any) { got = v.(SpellSlotState) }}}
	ApplyParams(p, nil)
	_ = got
}

func TestApplyParams_TurnBudget(t *testing.T) {
	var got TurnBudget
	p := Params{"budget": {Default: TurnBudget{}, Hint: HintTurnBudget, Get: func() any { return got }, Set: func(v any) { got = v.(TurnBudget) }}}
	ApplyParams(p, map[string]any{"budget": TurnBudget{ActionsUsed: []ActionType{ActionAttack}}})
	if len(got.ActionsUsed) != 1 || got.ActionsUsed[0] != ActionAttack {
		t.Errorf("HintTurnBudget: expected ActionsUsed=[attack], got %v", got.ActionsUsed)
	}
}

func TestApplyParams_TurnBudget_NilParams(t *testing.T) {
	var got TurnBudget
	p := Params{"budget": {Default: TurnBudget{}, Hint: HintTurnBudget, Get: func() any { return got }, Set: func(v any) { got = v.(TurnBudget) }}}
	ApplyParams(p, nil)
	_ = got
}
