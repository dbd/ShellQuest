package effect

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TestFeatureTypeKeyForEffect(t *testing.T) {
	data := []struct {
		t      types.EffectType
		outKey types.FeatureKey
		outOk  bool
	}{
		{types.EffectRaging, types.FeatureRaging, true},
		{types.EffectBlinded, types.FeatureUnknown, false},
	}
	for _, d := range data {
		out, ok := FeatureTypeKeyForEffect(d.t)
		if out != d.outKey {
			t.Errorf("expected %s, got %s", d.outKey, out)
		}
		if ok != d.outOk {
			t.Errorf("expected %t, got %t", d.outOk, ok)
		}
	}

}
