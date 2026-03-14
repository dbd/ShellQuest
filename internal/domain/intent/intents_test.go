package intent_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/intent"
)

func TestIntentNames(t *testing.T) {
	data := []struct {
		i   intent.Intent
		out string
	}{
		{intent.IntentEffect{}, "IntentEffect"},
		{intent.IntentDamage{}, "IntentDamage"},
		{intent.IntentCapabilities{}, "IntentCapabilities"},
		{intent.IntentFeatureGrant{}, "IntentFeatureGrant"},
		{intent.IntentAttack{}, "IntentAttack"},
		{intent.IntentActivate{}, "IntentActivate"},
		{intent.IntentEquip{}, "IntentEquip"},
		{intent.IntentUnequip{}, "IntentUnequip"},
		{intent.IntentDisposeItem{}, "IntentDisposeItem"},
		{intent.IntentGrantItem{}, "IntentGrantItem"},
	}
	for _, d := range data {
		if got := d.i.Name(); got != d.out {
			t.Errorf("expected %q, got %q", d.out, got)
		}
	}
}
