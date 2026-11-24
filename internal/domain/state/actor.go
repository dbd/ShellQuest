package state

import (
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/effect"
	"github.com/dbd/ShellQuest/internal/domain/faction"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type Actor struct {
	id   types.ActorID
	name string

	// Player stats before mods/bonuses
	baseStats types.Stats

	hp            int
	maxHp         int
	xp            int
	cr            float64
	baseMoveSpeed types.DistanceFeet

	classes map[types.ClassKey]types.ClassProgress

	spellSlotState types.SpellSlotState

	actionEconomy types.TurnBudget

	features feature.Manager
	effects  effect.Manager

	groups []faction.Group

	inventory types.Inventory
	equipment types.ActorEquipment

	species    types.SpeciesKey
	background types.BackgroundKey

	heroicInspiration bool
}

// Informational

func (a *Actor) ID() types.ActorID {
	return a.id
}

func (a *Actor) Name() string {
	return a.name
}

func (a *Actor) HP() int {
	return a.hp
}

func (a *Actor) MaxHP() int {
	return a.maxHp
}

func (a *Actor) XP() int {
	return a.xp
}

func (a *Actor) CR() float64 {
	return a.cr
}

func (a *Actor) HasFeature(f types.FeatureInstanceID) bool {
	return a.features.Has(f)
}

func (a *Actor) HasEffect(e types.EffectType) bool {
	return a.effects.Has(e)
}

func (a *Actor) HasAnyEffect(e []types.EffectType) bool {
	return a.effects.HasAny(e)
}

func (a *Actor) Features() []feature.Feature {
	return a.features.All()
}

// Hooks returns a fresh slice of the actor's features for hooks.Of. The slice is a
// copy so callers never hold the manager's storage, which Remove shifts in place.
func (a *Actor) Hooks() []hooks.Feature {
	all := a.features.All()
	out := make([]hooks.Feature, 0, len(all))
	for _, f := range all {
		out = append(out, f)
	}
	return out
}

func (a *Actor) Effects() []*types.Effect {
	return a.effects.All()
}

func (a *Actor) PreparedSpells() []types.SpellKey {
	spells := []types.SpellKey{}
	for _, c := range a.classes {
		spells = append(spells, c.PreparedSpells...)
	}
	return spells
}

func (a *Actor) PreparedSpellEntries() []types.PreparedSpellEntry {
	var entries []types.PreparedSpellEntry
	for ck, cp := range a.classes {
		for _, sk := range cp.PreparedSpells {
			entries = append(entries, types.PreparedSpellEntry{SpellKey: sk, ClassKey: ck})
		}
	}
	return entries
}

func (a *Actor) SpellClass(key types.SpellKey) ([]types.ClassKey, bool) {
	cs := []types.ClassKey{}
	var found bool
	for ck, cp := range a.classes {
		if slices.ContainsFunc(cp.KnownSpells, func(ik types.SpellKey) bool { return ik == key }) {
			cs = append(cs, ck)
			found = true
			continue
		}
	}
	return cs, found
}

func (a *Actor) Concentrating() *types.SpellKey {
	eff := a.effects.Get(types.EffectConcentrating)
	if eff != nil {
		return &eff.SpellKey
	}
	return nil
}

func (a *Actor) Groups() []faction.Group {
	return a.groups
}

func (a *Actor) IsDead() bool {
	return a.hp <= 0
}

func (a *Actor) Movement() types.DistanceFeet {
	return a.baseMoveSpeed
}

func (a *Actor) Stats() types.Stats {
	return a.baseStats
}

func (a *Actor) Proficiencies() types.Tags {
	t := make(types.Tags)
	for _, e := range a.effects.GetAll(types.EffectGrantedProficiency) {
		for k := range e.GrantedProficiency {
			t[k] = true
		}
	}
	for ck := range a.classes {
		if spec, ok := registry.GlobalRegistry.Classes.Get(ck); ok {
			for k := range spec.GrantedProficiency {
				t[k] = true
			}

		}
	}
	return t
}
func (a *Actor) ProficiencyBonus() int {
	tl := 0
	for _, c := range a.classes {
		tl += c.Level
	}
	pb := tl / 4
	if tl%4 > 0 {
		pb += 2
	} else {
		pb += 1
	}
	return pb
}

func (a *Actor) ClassLevel(class types.ClassKey) int {
	return a.classes[class].Level
}

func (a *Actor) Classes() map[types.ClassKey]types.ClassProgress {
	return a.classes
}

func (a *Actor) SpellSlotsRemaining() [10]int {
	return a.spellSlotState.SlotsCurrent
}

func (a *Actor) TurnBudget() types.TurnBudget {
	return a.actionEconomy
}

func (a *Actor) TotalLevel() int {
	tl := 0
	for _, c := range a.classes {
		tl += c.Level
	}
	return tl
}

func (a *Actor) Equipment() types.ActorEquipment {
	return a.equipment
}

func (a *Actor) Inventory() types.Inventory {
	return a.inventory
}

func (a *Actor) EquippedArmor() items.Armor {
	if a.equipment.Armor == nil {
		return nil
	}
	itm := a.inventory.GetItem(*a.equipment.Armor)
	if armor, ok := itm.(items.Armor); ok {
		return armor
	}
	return nil
}

func (a *Actor) EquippedWeapon() items.Weapon {
	if a.equipment.Weapon == nil {
		return nil
	}
	itm := a.inventory.GetItem(*a.equipment.Weapon)
	if weapon, ok := itm.(items.Weapon); ok {
		return weapon
	}
	return nil
}

func (a *Actor) EquippedShield() items.Shield {
	if a.equipment.Shield == nil {
		return nil
	}
	itm := a.inventory.GetItem(*a.equipment.Shield)
	if shield, ok := itm.(items.Shield); ok {
		return shield
	}
	return nil
}

func (a *Actor) HeroicInspiration() bool         { return a.heroicInspiration }
func (a *Actor) GrantHeroicInspiration()         { a.heroicInspiration = true }
func (a *Actor) Species() types.SpeciesKey       { return a.species }
func (a *Actor) Background() types.BackgroundKey { return a.background }

func (a *Actor) GetResource(key types.ResourceKey) *types.Resource {
	for _, cp := range a.classes {
		if cp.Resources == nil {
			continue
		}
		if k, ok := cp.Resources[key]; ok {
			return k
		}
	}
	return nil
}

func (a *Actor) BeforeActionHooks() []hooks.BeforeAction { return a.features.BeforeActionHooks() }
func (a *Actor) AfterActionHooks() []hooks.AfterAction   { return a.features.AfterActionHooks() }

func (a *Actor) BeforeAttackHooks() []hooks.BeforeAttack { return a.features.BeforeAttackHooks() }
func (a *Actor) OnHitHooks() []hooks.OnHit               { return a.features.OnHitHooks() }
func (a *Actor) ModifyAttackingDamageHooks() []hooks.ModifyAttackingDamage {
	return a.features.ModifyAttackingDamageHooks()
}
func (a *Actor) ModifyIncomingDamageHooks() []hooks.ModifyIncomingDamage {
	return a.features.ModifyIncomingDamageHooks()
}
func (a *Actor) BeforeDamageHooks() []hooks.BeforeDamage { return a.features.BeforeDamageHooks() }
func (a *Actor) AfterDamageHooks() []hooks.AfterDamage   { return a.features.AfterDamageHooks() }

func (a *Actor) OnTurnStartHooks() []hooks.OnTurnStart { return a.features.OnTurnStartHooks() }
func (a *Actor) OnTurnEndHooks() []hooks.OnTurnEnd     { return a.features.OnTurnEndHooks() }
func (a *Actor) ModifyTurnBudgetHooks() []hooks.ModifyTurnBudget {
	return a.features.ModifyTurnBudgetHooks()
}

func (a *Actor) BeforeTargetHooks() []hooks.BeforeTarget { return a.features.BeforeTargetHooks() }

func (a *Actor) ActivatablesHooks() []hooks.Activatable { return a.features.ActivatablesHooks() }
func (a *Actor) ReactionHooks() []hooks.Reaction        { return a.features.ReactionHooks() }

func (a *Actor) BeforeRollHooks() []hooks.BeforeRoll { return a.features.BeforeRollHooks() }
func (a *Actor) ModifyRollHooks() []hooks.ModifyRoll { return a.features.ModifyRollHooks() }
func (a *Actor) AfterRollHooks() []hooks.AfterRoll   { return a.features.AfterRollHooks() }

func (a *Actor) ModifyACHooks() []hooks.ModifyAC { return a.features.ModifyACHooks() }
func (a *Actor) DispelHooks() []hooks.Dispel     { return a.features.DispelHooks() }

func (a *Actor) ConcentrationHook() hooks.ConcentrationCheck { return a.features.ConcentrationHook() }

// Modifiers

func (a *Actor) applyDamage(amount int) {
	a.hp -= amount
}

func (a *Actor) applyHeal(amount int) {
	a.hp += amount
}

func (a *Actor) addFeature(f feature.Feature) {
	a.features.Add(f)
}

func (a *Actor) removeFeature(f types.FeatureInstanceID) bool {
	return a.features.Remove(f)
}

func (a *Actor) addEffect(e *types.Effect) error {
	return a.effects.Add(e)
}

func (a *Actor) removeEffect(e types.EffectType) int {
	return a.effects.Remove(e)
}

func (a *Actor) tickEffects() []types.Effect {
	return a.effects.Tick()
}

func (a *Actor) useAction() {
	a.actionEconomy.ActionsUsed += 1
}

func (a *Actor) useAttack() {
	a.actionEconomy.AttacksUsed += 1
}

func (a *Actor) useBonusAction() {
	a.actionEconomy.BonusActionUsed = true
}

func (a *Actor) useReaction() {
	a.actionEconomy.ReactionUsed = true
}

func (a *Actor) useMovement(distance types.DistanceTiles) {
	a.actionEconomy.MovementUsed += distance
}

// Saveable interface
func (a *Actor) ToParams() types.Params {
	classGet := func() (v any) {
		if a.classes == nil {
			a.classes = make(map[types.ClassKey]types.ClassProgress)
		}
		m := make(map[types.ClassKey]types.ClassProgress, len(a.classes))
		for k, c := range a.classes {
			m[k] = c
		}
		return m
	}
	classSet := func(v any) {
		m := v.(map[types.ClassKey]types.ClassProgress)
		if a.classes == nil {
			a.classes = make(map[types.ClassKey]types.ClassProgress, len(m))
		}
		for k, c := range m {
			a.classes[k] = c
		}
	}

	idSet := func(v any) {
		id := types.ActorID(v.(uint64))
		if id == types.InvalidActorID {
			id = types.NewActorID()
		}
		a.id = id
	}

	featuresGet := func() (v any) {
		fs := []feature.FeatureSpec{}
		if a.features == nil {
			a.features = feature.NewManager()
		}
		for _, f := range a.features.All() {
			switch f.Type() {
			case types.FeatureWeapon, types.FeatureArmor:
				continue
			}
			fs = append(fs, feature.FeatureSpec{Type: f.Type(), ID: f.ID(), Params: types.FlattenParams(f.ToParams())})
		}
		return fs
	}
	effectsGet := func() (v any) {
		effs := []types.Effect{}
		if a.effects == nil {
			a.effects = effect.NewManager()
		}
		for _, eff := range a.effects.All() {
			effs = append(effs, *eff)
		}
		return effs
	}
	invGet := func() (v any) {
		inv := []types.ItemSpec{}
		for _, ip := range a.inventory {
			i := *ip
			inv = append(inv, types.ItemSpec{Key: i.Key(), Params: types.FlattenParams(i.ToParams())})
		}
		return inv
	}
	groupsGet := func() any {
		keys := make([]types.GroupKey, len(a.groups))
		for i, g := range a.groups {
			keys[i] = g.Key()
		}
		return keys
	}
	groupsSet := func(v any) {
		keys := v.([]types.GroupKey)
		groups := make([]faction.Group, 0, len(keys))
		for _, k := range keys {
			if g, ok := faction.Lookup(k); ok {
				groups = append(groups, g)
			}
		}
		a.groups = groups
	}

	equipmentGet := func() (v any) {
		var as types.ItemInstanceID
		var ws types.ItemInstanceID
		if a.equipment.Armor != nil {
			as = *a.equipment.Armor
		}
		if a.equipment.Weapon != nil {
			ws = *a.equipment.Weapon
		}
		return types.ActorEquipmentSpec{Weapon: ws, Armor: as}
	}

	params := types.Params{
		"id": {
			Default: uint64(0),
			Hint:    types.HintID,
			Get:     func() any { return uint64(a.id) },
			Set:     idSet,
		},
		"name": {
			Default: "",
			Hint:    types.HintString,
			Get:     func() any { return a.name },
			Set:     func(v any) { a.name = v.(string) },
		},
		"hp": {
			Default: 0,
			Hint:    types.HintInt,
			Get:     func() any { return a.hp },
			Set:     func(v any) { a.hp = v.(int) },
		},
		"maxHp": {
			Default: 0,
			Hint:    types.HintInt,
			Get:     func() any { return a.maxHp },
			Set:     func(v any) { a.maxHp = v.(int) },
		},
		"xp": {
			Default: 0,
			Hint:    types.HintInt,
			Get:     func() any { return a.xp },
			Set:     func(v any) { a.xp = v.(int) },
		},
		"cr": {
			Default: 0.0,
			Hint:    types.HintFloat,
			Get:     func() any { return a.cr },
			Set:     func(v any) { a.cr = v.(float64) },
		},
		"baseMoveSpeed": {
			Default: 0,
			Hint:    types.HintInt,
			Get:     func() any { return a.baseMoveSpeed },
			Set:     func(v any) { a.baseMoveSpeed = types.DistanceFeet(v.(int)) },
		},
		"stats": {
			Default: types.DefaultStats(),
			Hint:    types.HintStats,
			Get:     func() any { return a.baseStats },
			Set:     func(v any) { a.baseStats = v.(types.Stats) },
		},
		"groups": {
			Default: []types.GroupKey{},
			Hint:    types.HintGroups,
			Get:     groupsGet,
			Set:     groupsSet,
		},
		"classes": {
			Default: map[types.ClassKey]types.ClassProgress{},
			Hint:    types.HintClassMap,
			Get:     classGet,
			Set:     classSet,
		},
		"spell_slot_state": {
			Default: types.SpellSlotState{},
			Hint:    types.HintSpellSlotState,
			Get:     func() any { return a.spellSlotState },
			Set:     func(v any) { a.spellSlotState = v.(types.SpellSlotState) },
		},
		"action_economy": {
			Default: types.TurnBudget{},
			Hint:    types.HintTurnBudget,
			Get:     func() any { return a.actionEconomy },
			Set:     func(v any) { a.actionEconomy = v.(types.TurnBudget) },
		},
		"features": {
			Default: nil,
			Hint:    types.HintFeatureSlice,
			Get:     featuresGet,
			Set:     func(v any) {},
		},
		"effects": {
			Default: nil,
			Hint:    types.HintEffectSlice,
			Get:     effectsGet,
			Set:     func(v any) {},
		},
		"inventory": {
			Default: nil,
			Hint:    types.HintInventory,
			Get:     invGet,
			Set:     func(v any) {},
		},
		"equipment": {
			Default: nil,
			Hint:    types.HintEquipment,
			Get:     equipmentGet,
			Set:     func(v any) {},
		},
		"species": {
			Default: string(types.SpeciesUnknown),
			Hint:    types.HintString,
			Get:     func() any { return string(a.species) },
			Set:     func(v any) { a.species = types.SpeciesKey(v.(string)) },
		},
		"background": {
			Default: string(types.BackgroundUnknown),
			Hint:    types.HintString,
			Get:     func() any { return string(a.background) },
			Set:     func(v any) { a.background = types.BackgroundKey(v.(string)) },
		},
	}
	return params
}
