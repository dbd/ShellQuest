package hooks_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type plainFeature struct{ id types.FeatureInstanceID }

func (f *plainFeature) ID() types.FeatureInstanceID { return f.id }

type onHitFeature struct{ plainFeature }

func (f *onHitFeature) OnHit(*hooks.AttackCtx) error { return nil }

type onHitACFeature struct{ plainFeature }

func (f *onHitACFeature) OnHit(*hooks.AttackCtx) error         { return nil }
func (f *onHitACFeature) ModifyAC(*hooks.ArmorClassCtx) error { return nil }

func ids[H hooks.Feature](hs []H) []types.FeatureInstanceID {
	out := make([]types.FeatureInstanceID, 0, len(hs))
	for _, h := range hs {
		out = append(out, h.ID())
	}
	return out
}

func TestOf(t *testing.T) {
	providers := []hooks.Feature{
		&onHitFeature{plainFeature{id: 1}},
		&plainFeature{id: 2},
		&onHitACFeature{plainFeature{id: 3}},
		&onHitFeature{plainFeature{id: 4}},
	}

	data := []struct {
		name string
		got  []types.FeatureInstanceID
		want []types.FeatureInstanceID
	}{
		{"OnHit keeps provider order", ids(hooks.Of[hooks.OnHit](providers)), []types.FeatureInstanceID{1, 3, 4}},
		{"ModifyAC matches the multi-hook feature", ids(hooks.Of[hooks.ModifyAC](providers)), []types.FeatureInstanceID{3}},
		{"no implementers", ids(hooks.Of[hooks.Dispel](providers)), []types.FeatureInstanceID{}},
		{"nil providers", ids(hooks.Of[hooks.OnHit](nil)), []types.FeatureInstanceID{}},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			if len(d.got) != len(d.want) {
				t.Fatalf("got %v, want %v", d.got, d.want)
			}
			for i := range d.want {
				if d.got[i] != d.want[i] {
					t.Fatalf("got %v, want %v", d.got, d.want)
				}
			}
		})
	}
}
