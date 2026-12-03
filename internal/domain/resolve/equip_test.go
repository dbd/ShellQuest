package resolve

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
	"github.com/dbd/ShellQuest/internal/testutil/fixtures"
)

func newDagger(t *testing.T) items.Weapon {
	t.Helper()
	d, err := items.NewWeapon(*fixtures.TemplateDagger())
	if err != nil {
		t.Fatalf("failed to create dagger: %v", err)
	}
	return d
}

// equipState places one actor holding itms and returns it with a state-backed Ctx.
func equipState(t *testing.T, itms ...types.Item) (*state.State, Ctx, *state.Actor) {
	t.Helper()
	fac, s := newTestState(t)
	a := addActor(t, fac, s, dummies.Actor().HP(10).Inventory(itms...), types.Pos{X: 1, Y: 1})
	return s, stateCtx(s, testutil.FixedRNGVal{Val: 10}), a
}

// TestResolveEquipIntent_Dagger is a full integration test:
// create item → equip intent → resolve → reduce → verify equipped weapon range and tags.
func TestResolveEquipIntent_Dagger(t *testing.T) {
	dagger := newDagger(t)
	s, ctx, actor := equipState(t, dagger)

	evts := route(t, s, ctx, intent.IntentEquip{
		TargetActorID:  actor.ID(),
		ItemInstanceID: dagger.ID(),
	})

	// Actor starts with unarmed strike equipped — expect UnequipItem(unarmed) + EquipItem(dagger).
	if len(evts) != 2 {
		t.Fatalf("want 2 events, got %d: %v", len(evts), evts)
	}
	if _, ok := evts[0].(events.UnequipItem); !ok {
		t.Fatalf("evts[0]: want UnequipItem, got %T", evts[0])
	}
	if _, ok := evts[1].(events.EquipItem); !ok {
		t.Fatalf("evts[1]: want EquipItem, got %T", evts[1])
	}

	weapon := actor.EquippedWeapon()
	if weapon == nil {
		t.Fatal("no weapon equipped after reduce")
	}

	// Melee: dagger has melee tag, valid within reach.
	if !weapon.Tags().Has(types.AttackMelee) {
		t.Error("dagger should have melee tag")
	}

	// Thrown: dagger has thrown tag, valid within normal range (no disadvantage).
	if !weapon.Tags().Has(types.AttackThrown) {
		t.Error("dagger should have thrown tag")
	}

	normalRange, longRange := weapon.Range()
	if normalRange != 20 {
		t.Errorf("thrown normal range: want 20, got %d", normalRange)
	}
	// Long range (disadvantage) — not yet implemented, but value should be present.
	if longRange != 60 {
		t.Errorf("thrown long range: want 60, got %d", longRange)
	}
}

// TestResolveEquipIntent_ReplacesWeapon verifies that equipping a second weapon
// emits an UnequipItem for the current weapon before the EquipItem.
func TestResolveEquipIntent_ReplacesWeapon(t *testing.T) {
	first, second := newDagger(t), newDagger(t)
	s, ctx, actor := equipState(t, first, second)

	// Equip first weapon.
	route(t, s, ctx, intent.IntentEquip{
		TargetActorID:  actor.ID(),
		ItemInstanceID: first.ID(),
	})

	// Equip second weapon — should unequip first.
	evts, err := eventsOf(ResolveEquipIntent(ctx, intent.IntentEquip{
		TargetActorID:  actor.ID(),
		ItemInstanceID: second.ID(),
	}))
	if err != nil {
		t.Fatalf("unexpected error equipping second: %v", err)
	}

	// Expect: UnequipItem(first), EquipItem(second).
	if len(evts) != 2 {
		t.Fatalf("want 2 events, got %d: %v", len(evts), evts)
	}
	unequip, ok := evts[0].(events.UnequipItem)
	if !ok {
		t.Fatalf("evts[0]: want UnequipItem, got %T", evts[0])
	}
	if unequip.Item == nil || unequip.Item.ID() != first.ID() {
		t.Errorf("UnequipItem.Item: want %d, got %v", first.ID(), unequip.Item)
	}
	if _, ok := evts[1].(events.EquipItem); !ok {
		t.Fatalf("evts[1]: want EquipItem, got %T", evts[1])
	}

	applyEvents(s, evts)

	weapon := actor.EquippedWeapon()
	if weapon == nil {
		t.Fatal("no weapon equipped after replace")
	}
	if weapon.ID() != second.ID() {
		t.Errorf("equipped weapon: want second dagger (%d), got %d", second.ID(), weapon.ID())
	}
}

// TestResolveEquipIntent_ActorNotFound verifies error when actor is not in lookup.
func TestResolveEquipIntent_ActorNotFound(t *testing.T) {
	_, s := newTestState(t)
	_, err := ResolveEquipIntent(stateCtx(s, testutil.FixedRNGVal{Val: 10}), intent.IntentEquip{
		TargetActorID:  99,
		ItemInstanceID: 1,
	})
	if err == nil {
		t.Fatal("expected error when actor not found")
	}
}

// TestResolveEquipIntent_ItemNotInInventory verifies error when item ID is not in actor's inventory.
func TestResolveEquipIntent_ItemNotInInventory(t *testing.T) {
	_, ctx, actor := equipState(t)
	_, err := ResolveEquipIntent(ctx, intent.IntentEquip{
		TargetActorID:  actor.ID(),
		ItemInstanceID: 999,
	})
	if err == nil {
		t.Fatal("expected error when item not in inventory")
	}
}

// TestResolveEquipIntent_ItemNotEquipable verifies error when the item is in the
// inventory but is not equipable.
func TestResolveEquipIntent_ItemNotEquipable(t *testing.T) {
	ropeTmpl := types.ItemTemplate{Key: "item.rope", BaseName: "Rope", Weight: 2}
	rope, err := items.NewItem(ropeTmpl)
	if err != nil {
		t.Fatalf("failed to create rope: %v", err)
	}
	fac, s := newTestState(t)
	if err := fac.ItemRegistry.RegisterTemplate(ropeTmpl); err != nil {
		t.Fatalf("RegisterTemplate: %v", err)
	}
	actor := addActor(t, fac, s, dummies.Actor().HP(10).Inventory(rope), types.Pos{X: 1, Y: 1})
	if actor.Inventory().GetItem(rope.ID()) == nil {
		t.Fatal("rope not in inventory; the test would pass for the wrong reason")
	}

	_, err = ResolveEquipIntent(stateCtx(s, testutil.FixedRNGVal{Val: 10}), intent.IntentEquip{
		TargetActorID:  actor.ID(),
		ItemInstanceID: rope.ID(),
	})
	if err == nil {
		t.Fatal("expected error when item is not equipable")
	}
}

// TestResolveEquipIntent_ReplacesArmor verifies that equipping a second armor emits UnequipItem for the first.
// func TestResolveEquipIntent_ReplacesArmor(t *testing.T) {
// 	actorID := types.ActorID(12)
//
// 	leatherSpec := types.ItemTemplate{
// 		Key:      "armor.leather",
// 		BaseName: "Leather Armor",
// 		Weight:   10,
// 		Armor:    &types.ArmorSpec{AC: 11, Category: types.ArmorCategoryLight},
// 	}
// 	first, err := items.NewArmor(leatherSpec)
// 	if err != nil {
// 		t.Fatalf("failed to create first armor: %v", err)
// 	}
// 	second, err := items.NewArmor(leatherSpec)
// 	if err != nil {
// 		t.Fatalf("failed to create second armor: %v", err)
// 	}
//
// 	var firstItem types.Item = first
// 	var secondItem types.Item = second
// 	f, err := state.NewFactory(nil, nil)
// 	if err != nil {
// 		t.Fatalf("unexpected error creating the factory: %v", err)
// 	}
// 	s, _ := f.NewState(state.StateConfig{World: TestWorld.NewDungeon()})
// 	actor, _ := f.NewActor(map[string]any{
// 		"id":    actorID,
// 		"hp":    10,
// 		"maxHp": 10,
// 		"inventory": []types.ItemSpec{
// 			{Key: firstItem.Key(), Params: firstItem.ToParams()},
// 			{Key: secondItem.Key(), Params: secondItem.ToParams()},
// 		},
// 	})
// 	s.Actors[actorID] = actor
//
// 	ctx := Ctx{
// 		HoarderLookup: func(id types.ActorID) (Hoarder, bool) {
// 			if id == actorID {
// 				return actor, true
// 			}
// 			return nil, false
// 		},
// 	}
//
// 	// Equip first armor.
// 	evts, err := ResolveEquipIntent(ctx, intent.IntentEquip{
// 		TargetActorID:  actorID,
// 		ItemInstanceID: first.ID(),
// 	})
// 	if err != nil {
// 		t.Fatalf("unexpected error equipping first: %v", err)
// 	}
// 	for _, e := range evts {
// 		state.Reduce(s, e)
// 	}
//
// 	// Equip second armor — should unequip first.
// 	evts, err = ResolveEquipIntent(ctx, intent.IntentEquip{
// 		TargetActorID:  actorID,
// 		ItemInstanceID: second.ID(),
// 	})
// 	if err != nil {
// 		t.Fatalf("unexpected error equipping second: %v", err)
// 	}
//
// 	// Expect: UnequipItem(first), EquipItem(second).
// 	if len(evts) != 2 {
// 		t.Fatalf("want 2 events, got %d: %v", len(evts), evts)
// 	}
// 	unequip, ok := evts[0].(events.UnequipItem)
// 	if !ok {
// 		t.Fatalf("evts[0]: want UnequipItem, got %T", evts[0])
// 	}
// 	if unequip.ItemID != first.ID() {
// 		t.Errorf("UnequipItem.ItemID: want %d, got %d", first.ID(), unequip.ItemID)
// 	}
// 	if _, ok := evts[1].(events.EquipItem); !ok {
// 		t.Fatalf("evts[1]: want EquipItem, got %T", evts[1])
// 	}
// }
