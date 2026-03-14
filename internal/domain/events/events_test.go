package events

import (
	"testing"
)

func TestEvents(t *testing.T) {
	data := []struct {
		e   Event
		out string
	}{
		{Attack{}, "Attack"},
		{DealDamage{}, "Deal Damage"},
		{ActorDied{}, "Actor Died"},
		{HitPointsChanged{}, "Hit Points Changed"},
		{ApplyEffect{}, "Apply Effect"},
		{ExpireEffect{}, "Expire Effect"},
		{TickEffects{}, "Tick Effects"},
		{GrantFeature{}, "Grant Feature"},
		{RemoveFeature{}, "Remove Feature"},
		{ActivateFeature{}, "Activate Feature"},
		{EquipItem{}, "Equip Item"},
		{UnequipItem{}, "Unequip Item"},
		{DisposeItem{}, "Dispose Item"},
		{GrantItem{}, "Grant Item"},
		{TurnStarted{}, "Turn Started"},
		{TurnEnded{}, "Turn Ended"},
		{TurnBudgetSpent{}, "Turn Budget Spent"},
	}
	for _, d := range data {
		out := d.e.EventKind()
		if out != d.out {
			t.Errorf("expected %s, got %s", d.out, out)
		}
	}

}
