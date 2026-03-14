package resolve_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/items"
	weaponpkg "github.com/dbd/ShellQuest/internal/domain/items/weapon"
	"github.com/dbd/ShellQuest/internal/domain/resolve"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// TestResolveEquipIntent_Dagger is a full integration test:
// create item → equip intent → resolve → reduce → verify equipped weapon range and tags.
func TestResolveEquipIntent_Dagger(t *testing.T) {
	actorID := types.ActorID(10)

	dagger, err := items.NewWeapon(*weaponpkg.TemplateDagger())
	if err != nil {
		t.Fatalf("failed to create dagger: %v", err)
	}

	var dagItem types.Item = dagger
	f := state.Factory{}
	s, _ := f.NewState(state.StateConfig{})
	actor, _ := f.NewActor(state.ActorConfig{
		ActorID:   actorID,
		Hp:        10,
		Maxhp:     10,
		Inventory: types.Inventory{&dagItem},
	})
	s.Actors[actorID] = actor

	ctx := resolve.Ctx{
		ActorLookup: func(id types.ActorID) (resolve.Combatant, bool) {
			if id == actorID {
				return actor, true
			}
			return nil, false
		},
	}

	evts, err := resolve.ResolveEquipIntent(ctx, intent.IntentEquip{
		TargetActorID:  actorID,
		ItemInstanceID: dagger.ID(),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// No existing weapon — expect a single EquipItem event.
	if len(evts) != 1 {
		t.Fatalf("want 1 event, got %d: %v", len(evts), evts)
	}
	if _, ok := evts[0].(events.EquipItem); !ok {
		t.Fatalf("evts[0]: want EquipItem, got %T", evts[0])
	}

	for _, e := range evts {
		state.Reduce(s, e)
	}

	a, ok := s.Actor(actorID)
	if !ok {
		t.Fatal("actor not found in state")
	}

	weapon := a.EquippedWeapon()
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
	actorID := types.ActorID(11)

	first, err := items.NewWeapon(*weaponpkg.TemplateDagger())
	if err != nil {
		t.Fatalf("failed to create first dagger: %v", err)
	}
	second, err := items.NewWeapon(*weaponpkg.TemplateDagger())
	if err != nil {
		t.Fatalf("failed to create second dagger: %v", err)
	}

	var firstItem types.Item = first
	var secondItem types.Item = second
	f := state.Factory{}
	s, _ := f.NewState(state.StateConfig{})
	actor, _ := f.NewActor(state.ActorConfig{
		ActorID:   actorID,
		Hp:        10,
		Maxhp:     10,
		Inventory: types.Inventory{&firstItem, &secondItem},
	})
	s.Actors[actorID] = actor

	ctx := resolve.Ctx{
		ActorLookup: func(id types.ActorID) (resolve.Combatant, bool) {
			if id == actorID {
				return actor, true
			}
			return nil, false
		},
	}

	// Equip first weapon.
	evts, err := resolve.ResolveEquipIntent(ctx, intent.IntentEquip{
		TargetActorID:  actorID,
		ItemInstanceID: first.ID(),
	})
	if err != nil {
		t.Fatalf("unexpected error equipping first: %v", err)
	}
	for _, e := range evts {
		state.Reduce(s, e)
	}

	// Equip second weapon — should unequip first.
	evts, err = resolve.ResolveEquipIntent(ctx, intent.IntentEquip{
		TargetActorID:  actorID,
		ItemInstanceID: second.ID(),
	})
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
	if unequip.ItemID != first.ID() {
		t.Errorf("UnequipItem.ItemID: want %d, got %d", first.ID(), unequip.ItemID)
	}
	if _, ok := evts[1].(events.EquipItem); !ok {
		t.Fatalf("evts[1]: want EquipItem, got %T", evts[1])
	}

	for _, e := range evts {
		state.Reduce(s, e)
	}

	a, ok := s.Actor(actorID)
	if !ok {
		t.Fatal("actor not found in state")
	}
	weapon := a.EquippedWeapon()
	if weapon == nil {
		t.Fatal("no weapon equipped after replace")
	}
	if weapon.ID() != second.ID() {
		t.Errorf("equipped weapon: want second dagger (%d), got %d", second.ID(), weapon.ID())
	}
}
