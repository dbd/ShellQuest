package state

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/types"
	TestWorld "github.com/dbd/ShellQuest/internal/testutil/world"
)

// reduceCtx is the ReduceCtx a test reduces s with: it traces to s.Sink.
func reduceCtx(s *State) ReduceCtx { return ReduceCtx{Sink: s.Sink} }

var testWeaponSpec = types.ItemTemplate{
	Key:      "weapon.sword",
	BaseName: "Sword",
	Weight:   3,
	Weapon: &types.WeaponSpec{
		BaseDamage: 4,
		ToHit:      2,
	},
}

var testArmorSpec = types.ItemTemplate{
	Key:      "armor.leather",
	BaseName: "Leather Armor",
	Weight:   10,
	Armor: &types.ArmorSpec{
		AC:       11,
		Category: types.ArmorCategoryLight,
	},
}

// makeItemInventory returns an Inventory containing a plain Item (not Equipable).
func makeItemInventory() (types.Inventory, types.ItemInstanceID) {
	i, _ := items.NewItem(types.ItemTemplate{Key: "item.rope", BaseName: "Rope", Weight: 2})
	var ti types.Item = i
	return types.Inventory{&ti}, i.ID()
}

// makeWeaponInventory returns an Inventory containing a WeaponItem with the given spec.
func makeWeaponInventory(spec types.ItemTemplate) (types.Inventory, types.ItemInstanceID) {
	w, err := items.NewWeapon(spec)
	if err != nil {
		panic(err)
	}
	var i types.Item = w
	inv := types.Inventory{&i}
	return inv, w.ID()
}

// makeArmorInventory returns an Inventory containing an ArmorItem with the given spec.
func makeArmorInventory(spec types.ItemTemplate) (types.Inventory, types.ItemInstanceID) {
	a, err := items.NewArmor(spec)
	if err != nil {
		panic(err)
	}
	var i types.Item = a
	inv := types.Inventory{&i}
	return inv, a.ID()
}

// newActorInState creates a State with a single Actor already registered.
func newActorInState(t *testing.T, actorID types.ActorID, hp int) (*State, *Actor) {
	t.Helper()
	f := &Factory{}
	s, err := f.NewState(StateConfig{World: TestWorld.NewDungeon()})
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	actor, err := f.NewActor(map[string]any{"id": uint64(actorID), "hp": hp, "maxHp": hp})
	if err != nil {
		t.Fatalf("NewActor: %v", err)
	}
	s.Actors[actorID] = actor
	return s, actor
}
