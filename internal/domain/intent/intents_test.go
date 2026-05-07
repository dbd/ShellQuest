package intent

import (
	"testing"
)

func TestIntentNames(t *testing.T) {
	data := []struct {
		i   Intent
		out string
	}{
		{IntentEffect{}, "IntentEffect"},
		{IntentDamage{}, "IntentDamage"},
		{IntentCapabilities{}, "IntentCapabilities"},
		{IntentFeatureGrant{}, "IntentFeatureGrant"},
		{IntentAttack{}, "IntentAttack"},
		{IntentActivate{}, "IntentActivate"},
		{IntentEquip{}, "IntentEquip"},
		{IntentUnequip{}, "IntentUnequip"},
		{IntentDisposeItem{}, "IntentDisposeItem"},
		{IntentGrantItem{}, "IntentGrantItem"},
		{IntentMove{}, "IntentMove"},
		{IntentReact{}, "IntentReact"},
		{IntentEndTurn{}, "IntentEndTurn"},
		{IntentPromptResponse{}, "IntentPromptResponse"},
	}
	for _, d := range data {
		if got := d.i.Name(); got != d.out {
			t.Errorf("expected %q, got %q", d.out, got)
		}
	}
}
