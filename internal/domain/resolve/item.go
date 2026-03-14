package resolve

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func ResolveEquipIntent(ctx Ctx, intent intent.IntentEquip) ([]events.Event, error) {
	actor, ok := ctx.HoarderLookup(intent.TargetActorID)
	if !ok {
		return nil, fmt.Errorf("failed to lookup actor: %d", intent.TargetActorID)
	}
	item := actor.Inventory().GetItem(intent.ItemInstanceID)
	if item == nil {
		return nil, fmt.Errorf("failed to lookup inventory item on actor: %d", intent.ItemInstanceID)
	}
	if _, ok := item.(items.Equipable); !ok {
		return nil, fmt.Errorf("item is not equipable: %d", intent.ItemInstanceID)
	}
	var evts []events.Event
	switch item.Type() {
	case types.ItemArmor:
		if actor.Equipment().Armor != nil {
			evts = append(evts, events.UnequipItem{TargetID: actor.ID(), ItemID: *actor.Equipment().Armor})
		}
	case types.ItemWeapon:
		if actor.Equipment().Weapon != nil {
			evts = append(evts, events.UnequipItem{TargetID: actor.ID(), ItemID: *actor.Equipment().Weapon})
		}
	}
	evts = append(evts, events.EquipItem{TargetID: actor.ID(), ItemID: intent.ItemInstanceID})

	return evts, nil
}
