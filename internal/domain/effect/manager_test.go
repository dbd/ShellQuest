package effect

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TestManagerAdd(t *testing.T) {
	con := types.Effect{Type: types.EffectConcentrating}
	data := []struct {
		m      manager
		t      types.Effect
		outErr error
		outLen int
		err    bool
	}{
		{*NewManager(), types.Effect{}, nil, 1, false},
		{manager{effects: []*types.Effect{&con}}, types.Effect{}, nil, 2, false},
		{manager{effects: []*types.Effect{&con}}, con, nil, 1, true},
	}
	for _, d := range data {
		err := d.m.Add(&d.t)
		if err != nil {
			if !d.err {
				t.Errorf("unexpected error while Adding effect: %s", err.Error())
			}
		}
		if d.outLen != len(d.m.All()) {
			t.Errorf("expected %d effects, got %d", d.outLen, len(d.m.All()))
		}
	}
}

func TestManagerRemoveByIndex(t *testing.T) {
	a := types.Effect{Type: types.EffectBlinded}
	b := types.Effect{Type: types.EffectCharmed}
	c := types.Effect{Type: types.EffectPoisoned}
	data := []struct {
		effects []*types.Effect
		index   int
		outLen  int
	}{
		{[]*types.Effect{&a, &b, &c}, 1, 2},  // remove middle
		{[]*types.Effect{&a, &b, &c}, 0, 2},  // remove first
		{[]*types.Effect{&a, &b, &c}, 2, 2},  // remove last
		{[]*types.Effect{&a, &b, &c}, -1, 3}, // out of range: no-op
		{[]*types.Effect{&a, &b, &c}, 3, 3},  // out of range: no-op
	}
	for _, d := range data {
		m := manager{effects: d.effects}
		m.RemoveByIndex(d.index)
		if len(m.All()) != d.outLen {
			t.Errorf("index %d: expected %d effects, got %d", d.index, d.outLen, len(m.All()))
		}
	}
}

func TestManagerRemove(t *testing.T) {
	a := types.Effect{Type: types.EffectBlinded}
	b := types.Effect{Type: types.EffectBlinded}
	c := types.Effect{Type: types.EffectPoisoned}
	data := []struct {
		effects    []*types.Effect
		effectType types.EffectType
		outRemoved int
		outLen     int
	}{
		{[]*types.Effect{&a, &b, &c}, types.EffectBlinded, 2, 1},
		{[]*types.Effect{&a, &b, &c}, types.EffectPoisoned, 1, 2},
		{[]*types.Effect{&a, &b, &c}, types.EffectCharmed, 0, 3},
	}
	for _, d := range data {
		m := manager{effects: d.effects}
		removed := m.Remove(d.effectType)
		if removed != d.outRemoved {
			t.Errorf("expected %d removed, got %d", d.outRemoved, removed)
		}
		if len(m.All()) != d.outLen {
			t.Errorf("expected %d effects, got %d", d.outLen, len(m.All()))
		}
	}
}

func TestManagerRemoveByFeatureSource(t *testing.T) {
	a := types.Effect{Type: types.EffectBlinded, FeatureSourceID: 1}
	b := types.Effect{Type: types.EffectCharmed, FeatureSourceID: 1}
	c := types.Effect{Type: types.EffectPoisoned, FeatureSourceID: 2}
	data := []struct {
		effects    []*types.Effect
		source     types.FeatureInstanceID
		outRemoved int
		outLen     int
	}{
		{[]*types.Effect{&a, &b, &c}, 1, 2, 1},
		{[]*types.Effect{&a, &b, &c}, 2, 1, 2},
		{[]*types.Effect{&a, &b, &c}, 99, 0, 3},
	}
	for _, d := range data {
		m := manager{effects: d.effects}
		removed := m.RemoveByFeatureSource(d.source)
		if removed != d.outRemoved {
			t.Errorf("source %d: expected %d removed, got %d", d.source, d.outRemoved, removed)
		}
		if len(m.All()) != d.outLen {
			t.Errorf("source %d: expected %d effects, got %d", d.source, d.outLen, len(m.All()))
		}
	}
}

func TestManagerRemoveByActorSource(t *testing.T) {
	a := types.Effect{Type: types.EffectBlinded, ActorSourceID: 10}
	b := types.Effect{Type: types.EffectCharmed, ActorSourceID: 10}
	c := types.Effect{Type: types.EffectPoisoned, ActorSourceID: 20}
	data := []struct {
		effects    []*types.Effect
		source     types.ActorID
		outRemoved int
		outLen     int
	}{
		{[]*types.Effect{&a, &b, &c}, 10, 2, 1},
		{[]*types.Effect{&a, &b, &c}, 20, 1, 2},
		{[]*types.Effect{&a, &b, &c}, 99, 0, 3},
	}
	for _, d := range data {
		m := manager{effects: d.effects}
		removed := m.RemoveByActorSource(d.source)
		if removed != d.outRemoved {
			t.Errorf("actor %d: expected %d removed, got %d", d.source, d.outRemoved, removed)
		}
		if len(m.All()) != d.outLen {
			t.Errorf("actor %d: expected %d effects, got %d", d.source, d.outLen, len(m.All()))
		}
	}
}

func TestManagerRemoveConcentration(t *testing.T) {
	con1 := types.Effect{Type: types.EffectConcentrating}
	con2 := types.Effect{Type: types.EffectConcentrating}
	plain := types.Effect{Type: types.EffectBlinded}
	data := []struct {
		effects    []*types.Effect
		outRemoved int
		outLen     int
		err        bool
	}{
		{[]*types.Effect{&con1, &plain, &con2}, 2, 2, true},
		{[]*types.Effect{&con1, &plain}, 1, 2, false},
		{[]*types.Effect{&plain}, 0, 1, false},
		{[]*types.Effect{}, 0, 0, false},
	}
	for _, d := range data {
		m := manager{}
		var err error
		for _, eff := range d.effects {
			err = m.Add(eff)
			if err != nil {
				break
			}
		}
		if d.err && err == nil {
			t.Errorf("unexpected err returned from Add: %s", err)
		}
		if len(m.All()) != d.outLen {
			t.Errorf("expected %d effects, got %d", d.outLen, len(m.All()))
		}
	}
}

func TestManagerHas(t *testing.T) {
	a := types.Effect{Type: types.EffectBlinded}
	data := []struct {
		effects    []*types.Effect
		effectType types.EffectType
		out        bool
	}{
		{[]*types.Effect{&a}, types.EffectBlinded, true},
		{[]*types.Effect{&a}, types.EffectCharmed, false},
		{[]*types.Effect{}, types.EffectBlinded, false},
	}
	for _, d := range data {
		m := manager{effects: d.effects}
		if m.Has(d.effectType) != d.out {
			t.Errorf("has(%s): expected %t, got %t", d.effectType, d.out, m.Has(d.effectType))
		}
	}
}

func TestManagerHasAny(t *testing.T) {
	a := types.Effect{Type: types.EffectBlinded}
	data := []struct {
		effects    []*types.Effect
		effectType types.EffectType
		out        bool
	}{
		{[]*types.Effect{&a}, types.EffectBlinded, true},
		{[]*types.Effect{&a}, types.EffectCharmed, false},
		{[]*types.Effect{}, types.EffectBlinded, false},
	}
	for _, d := range data {
		m := manager{effects: d.effects}
		if m.HasAny([]types.EffectType{d.effectType}) != d.out {
			t.Errorf("has(%s): expected %t, got %t", d.effectType, d.out, m.Has(d.effectType))
		}
	}
}

func TestManagerGet(t *testing.T) {
	a := types.Effect{Type: types.EffectBlinded}
	b := types.Effect{Type: types.EffectCharmed}
	data := []struct {
		effects    []*types.Effect
		effectType types.EffectType
		outNil     bool
		outType    types.EffectType
	}{
		{[]*types.Effect{&a, &b}, types.EffectBlinded, false, types.EffectBlinded},
		{[]*types.Effect{&a, &b}, types.EffectCharmed, false, types.EffectCharmed},
		{[]*types.Effect{&a, &b}, types.EffectPoisoned, true, ""},
	}
	for _, d := range data {
		m := manager{effects: d.effects}
		got := m.Get(d.effectType)
		if d.outNil && got != nil {
			t.Errorf("get(%s): expected nil, got %v", d.effectType, got)
		}
		if !d.outNil && (got == nil || got.Type != d.outType) {
			t.Errorf("get(%s): expected type %s, got %v", d.effectType, d.outType, got)
		}
	}
}

func TestManagerGetAll(t *testing.T) {
	a := types.Effect{Type: types.EffectBlinded}
	b := types.Effect{Type: types.EffectBlinded}
	c := types.Effect{Type: types.EffectCharmed}
	data := []struct {
		effects    []*types.Effect
		effectType types.EffectType
		outLen     int
	}{
		{[]*types.Effect{&a, &b, &c}, types.EffectBlinded, 2},
		{[]*types.Effect{&a, &b, &c}, types.EffectCharmed, 1},
		{[]*types.Effect{&a, &b, &c}, types.EffectPoisoned, 0},
	}
	for _, d := range data {
		m := manager{effects: d.effects}
		got := m.GetAll(d.effectType)
		if len(got) != d.outLen {
			t.Errorf("getAll(%s): expected %d, got %d", d.effectType, d.outLen, len(got))
		}
	}
}

func TestManagerCount(t *testing.T) {
	a := types.Effect{}
	b := types.Effect{}
	data := []struct {
		effects []*types.Effect
		out     int
	}{
		{[]*types.Effect{}, 0},
		{[]*types.Effect{&a}, 1},
		{[]*types.Effect{&a, &b}, 2},
	}
	for _, d := range data {
		m := manager{effects: d.effects}
		if m.Count() != d.out {
			t.Errorf("expected %d, got %d", d.out, m.Count())
		}
	}
}

func TestManagerTick(t *testing.T) {
	expiring := types.Effect{Type: types.EffectBlinded, Ticks: 1}
	lasting := types.Effect{Type: types.EffectCharmed, Ticks: 5}
	indefinite := types.Effect{Type: types.EffectPoisoned, Duration: types.DurationIndefinite, Ticks: 1}
	data := []struct {
		effects     []*types.Effect
		outExpired  int
		outRemained int
	}{
		{[]*types.Effect{&expiring, &lasting}, 1, 2},
		{[]*types.Effect{&indefinite}, 0, 1},
		{[]*types.Effect{}, 0, 0},
	}
	for _, d := range data {
		m := manager{effects: d.effects}
		expired := m.Tick()
		if len(expired) != d.outExpired {
			t.Errorf("expected %d expired, got %d", d.outExpired, len(expired))
		}
		if len(m.All()) != d.outRemained {
			t.Errorf("expected %d remaining, got %d", d.outRemained, len(m.All()))
		}
	}
}

func TestManagerIsConcentrating(t *testing.T) {
	con := types.Effect{Type: types.EffectConcentrating}
	plain := types.Effect{}
	data := []struct {
		effects []*types.Effect
		out     bool
	}{
		{[]*types.Effect{&con}, true},
		{[]*types.Effect{&plain}, false},
		{[]*types.Effect{&plain, &con}, true},
		{[]*types.Effect{}, false},
	}
	for _, d := range data {
		m := manager{effects: d.effects}
		if m.IsConcentrating() != d.out {
			t.Errorf("expected %t, got %t", d.out, m.IsConcentrating())
		}
	}
}

func TestManagerExtend(t *testing.T) {
	mk := func(typ types.EffectType, ticks types.Tick) *types.Effect {
		return &types.Effect{Type: typ, Ticks: ticks}
	}
	data := []struct {
		effects     []*types.Effect
		effectType  types.EffectType
		additional  int
		outExtended int
		outTicks    types.Tick
	}{
		{[]*types.Effect{mk(types.EffectBlinded, 3), mk(types.EffectCharmed, 3)}, types.EffectBlinded, 2, 1, 5},
		{[]*types.Effect{mk(types.EffectBlinded, 3), mk(types.EffectBlinded, 3)}, types.EffectBlinded, 2, 2, 5},
		{[]*types.Effect{mk(types.EffectBlinded, 3), mk(types.EffectCharmed, 3)}, types.EffectPoisoned, 2, 0, 3},
	}
	for _, d := range data {
		m := manager{effects: d.effects}
		extended := m.Extend(d.effectType, d.additional)
		if extended != d.outExtended {
			t.Errorf("extend(%s, %d): expected %d extended, got %d", d.effectType, d.additional, d.outExtended, extended)
		}
		for _, e := range m.All() {
			if e.Type == d.effectType && e.Ticks != d.outTicks {
				t.Errorf("extend(%s, %d): expected ticks %d, got %d", d.effectType, d.additional, d.outTicks, e.Ticks)
			}
		}
	}
}
