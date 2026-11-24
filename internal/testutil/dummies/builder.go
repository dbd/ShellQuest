package dummies

import (
	"fmt"
	"maps"
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// ActorBuilder builds a state.Actor through state.Factory.NewActor, so built
// actors get the same defaults and grants as any other actor. Each method sets
// one actor param with the type NewActor expects.
type ActorBuilder struct {
	params   map[string]any
	classes  map[types.ClassKey]types.ClassProgress
	features []feature.FeatureSpec
	stubs    []feature.Feature
	items    []types.ItemSpec
}

func Actor() *ActorBuilder {
	return &ActorBuilder{
		params:  map[string]any{},
		classes: map[types.ClassKey]types.ClassProgress{},
	}
}

func (b *ActorBuilder) ID(id types.ActorID) *ActorBuilder {
	b.params["id"] = uint64(id)
	return b
}

func (b *ActorBuilder) Name(name string) *ActorBuilder {
	b.params["name"] = name
	return b
}

// HP sets both current and maximum hit points.
func (b *ActorBuilder) HP(hp int) *ActorBuilder {
	b.params["hp"] = hp
	b.params["maxHp"] = hp
	return b
}

func (b *ActorBuilder) CR(cr float64) *ActorBuilder {
	b.params["cr"] = cr
	return b
}

func (b *ActorBuilder) MoveSpeed(feet types.DistanceFeet) *ActorBuilder {
	b.params["baseMoveSpeed"] = int(feet)
	return b
}

func (b *ActorBuilder) Stats(s types.Stats) *ActorBuilder {
	b.params["stats"] = s
	return b
}

func (b *ActorBuilder) Groups(groups ...types.GroupKey) *ActorBuilder {
	b.params["groups"] = groups
	return b
}

func (b *ActorBuilder) Species(key types.SpeciesKey) *ActorBuilder {
	b.params["species"] = string(key)
	return b
}

func (b *ActorBuilder) Class(key types.ClassKey, level int) *ActorBuilder {
	cp := b.classes[key]
	cp.Class = key
	cp.Level = level
	b.classes[key] = cp
	return b
}

func (b *ActorBuilder) KnownSpells(class types.ClassKey, spells ...types.SpellKey) *ActorBuilder {
	cp := b.classes[class]
	cp.Class = class
	cp.KnownSpells = append(cp.KnownSpells, spells...)
	b.classes[class] = cp
	return b
}

func (b *ActorBuilder) PreparedSpells(class types.ClassKey, spells ...types.SpellKey) *ActorBuilder {
	cp := b.classes[class]
	cp.Class = class
	cp.PreparedSpells = append(cp.PreparedSpells, spells...)
	b.classes[class] = cp
	return b
}

// ResourceUsed marks uses of a class resource as spent. NewActor sets the
// pool's capacity from the class level and never resets Used.
func (b *ActorBuilder) ResourceUsed(class types.ClassKey, key types.ResourceKey, used int) *ActorBuilder {
	cp := b.classes[class]
	cp.Class = class
	if cp.Resources == nil {
		cp.Resources = map[types.ResourceKey]*types.Resource{}
	}
	cp.Resources[key] = &types.Resource{Used: used}
	b.classes[class] = cp
	return b
}

func (b *ActorBuilder) SpellSlots(slots [10]int) *ActorBuilder {
	b.params["spell_slot_state"] = types.SpellSlotState{SlotsCurrent: slots}
	return b
}

func (b *ActorBuilder) Budget(budget types.TurnBudget) *ActorBuilder {
	b.params["action_economy"] = budget
	return b
}

// Inventory adds items to the actor's inventory. They are rebuilt from their
// params by the factory's item registry, keeping their instance IDs.
func (b *ActorBuilder) Inventory(itms ...types.Item) *ActorBuilder {
	for _, itm := range itms {
		b.items = append(b.items, types.ItemSpec{Key: itm.Key(), Params: types.FlattenParams(itm.ToParams())})
	}
	return b
}

// FeatureSpec grants a registered feature with the given params.
func (b *ActorBuilder) FeatureSpec(key types.FeatureKey, params map[string]any) *ActorBuilder {
	b.features = append(b.features, feature.FeatureSpec{Type: key, Params: params})
	return b
}

// Feature grants a preconfigured feature, typically a testutil stub. Build
// registers a factory for f.Type() that returns f, so every stub needs a
// FeatureKey not already registered on the factory.
func (b *ActorBuilder) Feature(f feature.Feature) *ActorBuilder {
	b.stubs = append(b.stubs, f)
	return b
}

func (b *ActorBuilder) Build(fac *state.Factory) (*state.Actor, error) {
	features := append([]feature.FeatureSpec{}, b.features...)
	for _, stub := range b.stubs {
		err := fac.FeatureRegistry.RegisterFactory(stub.Type(), func(map[string]any, feature.Ctx) (feature.Feature, error) {
			return stub, nil
		})
		if err != nil {
			return nil, fmt.Errorf("register stub feature %v: %w", stub.Type(), err)
		}
		features = append(features, feature.FeatureSpec{Type: stub.Type(), ID: stub.ID()})
	}

	params := maps.Clone(b.params)
	if len(b.classes) > 0 {
		params["classes"] = b.cloneClasses()
	}
	if len(features) > 0 {
		params["features"] = features
	}
	if len(b.items) > 0 {
		params["inventory"] = b.items
	}
	return fac.NewActor(params)
}

// cloneClasses deep-copies the class map so two builds from one builder share
// nothing. NewActor writes pool capacity through the *Resource pointers.
func (b *ActorBuilder) cloneClasses() map[types.ClassKey]types.ClassProgress {
	out := make(map[types.ClassKey]types.ClassProgress, len(b.classes))
	for k, cp := range b.classes {
		cp.KnownSpells = slices.Clone(cp.KnownSpells)
		cp.PreparedSpells = slices.Clone(cp.PreparedSpells)
		if cp.Resources != nil {
			res := make(map[types.ResourceKey]*types.Resource, len(cp.Resources))
			for rk, r := range cp.Resources {
				c := *r
				res[rk] = &c
			}
			cp.Resources = res
		}
		out[k] = cp
	}
	return out
}
