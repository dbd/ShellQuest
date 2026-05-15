package events

import (
	"testing"
)

func TestEvents(t *testing.T) {
	data := []struct {
		e   Event
		out string
	}{
		{Attack{}, TypeAttack},
		{DealDamage{}, TypeDealDamage},
		{ActorDied{}, TypeActorDied},
		{HitPointsChanged{}, TypeHitPointsChanged},
		{ApplyEffect{}, TypeApplyEffect},
		{ExpireEffect{}, TypeExpireEffect},
		{TickEffects{}, TypeTickEffects},
		{GrantFeature{}, TypeGrantFeature},
		{RemoveFeature{}, TypeRemoveFeature},
		{ActivateFeature{}, TypeActivateFeature},
		{EquipItem{}, TypeEquipItem},
		{UnequipItem{}, TypeUnequipItem},
		{DisposeItem{}, TypeDisposeItem},
		{GrantItem{}, TypeGrantItem},
		{TurnStarted{}, TypeTurnStarted},
		{TurnEnded{}, TypeTurnEnded},
		{TurnBudgetSpent{}, TypeTurnBudgetSpent},
		{Move{}, TypeMove},
		{Negate{}, TypeNegate},
		{HealDamage{}, TypeHealDamage},
		{Targeted{}, TypeTargeted},
		{SavingThrow{}, TypeSavingThrow},
		{DispelEffects{}, TypeDispelEffects},
		{Push{}, TypePush},
		{SpellCast{}, TypeSpellCast},
		{SpellSlotUsed{}, TypeSpellSlotUsed},
	}
	for _, d := range data {
		out := d.e.EventKind()
		if out != d.out {
			t.Errorf("expected %s, got %s", d.out, out)
		}
	}

}
