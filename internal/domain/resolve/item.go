package resolve

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func ResolveEquipIntent(ctx Ctx, i intent.IntentEquip) (Result, error) {
	actor, ok := ctx.HoarderLookup(i.TargetActorID)
	if !ok {
		return Result{}, fmt.Errorf("failed to lookup actor: %d", i.TargetActorID)
	}
	item := actor.Inventory().GetItem(i.ItemInstanceID)
	if item == nil {
		return Result{}, fmt.Errorf("failed to lookup inventory item on actor: %d", i.ItemInstanceID)
	}
	if _, ok := item.(items.Equipable); !ok {
		return Result{}, fmt.Errorf("item is not equipable: %d", i.ItemInstanceID)
	}
	var evts []events.Event
	switch item.Type() {
	case types.ItemArmor:
		if actor.Equipment().Armor != nil {
			evts = append(evts, events.UnequipItem{TargetID: actor.ID(), Item: actor.Inventory().GetItem(*actor.Equipment().Armor)})
		}
	case types.ItemWeapon:
		if actor.Equipment().Weapon != nil {
			evts = append(evts, events.UnequipItem{TargetID: actor.ID(), Item: actor.Inventory().GetItem(*actor.Equipment().Weapon)})
		}
	}
	evts = append(evts, events.EquipItem{TargetID: actor.ID(), Item: item})

	return Result{Events: evts}, nil
}

func ResolveUnequipIntent(ctx Ctx, i intent.IntentUnequip) (Result, error) {
	actor, ok := ctx.HoarderLookup(i.TargetActorID)
	if !ok {
		return Result{}, fmt.Errorf("failed to lookup actor: %d", i.TargetActorID)
	}
	item := actor.Inventory().GetItem(i.ItemInstanceID)
	if item == nil {
		return Result{}, fmt.Errorf("failed to lookup inventory item on actor: %d", i.ItemInstanceID)
	}
	if _, ok := item.(items.Equipable); !ok {
		return Result{}, fmt.Errorf("item is not equipable: %d", i.ItemInstanceID)
	}
	var evts []events.Event
	switch item.Type() {
	case types.ItemArmor:
		if actor.Equipment().Armor != nil && i.ItemInstanceID == *actor.Equipment().Armor {
			evts = append(evts, events.UnequipItem{TargetID: actor.ID(), Item: item})
		}
	case types.ItemWeapon:
		if actor.Equipment().Weapon != nil && i.ItemInstanceID == *actor.Equipment().Weapon {
			evts = append(evts, events.UnequipItem{TargetID: actor.ID(), Item: item})
		}
	}

	return Result{Events: evts}, nil
}
