package game

import (
	"maps"

	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/resolve"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

type Snapshot struct {
	Actors        map[types.ActorID]ActorSnapshot
	Mode          Mode
	Combat        CombatSnapshot
	Exploration   ExplorationSnapshot
	WorldSnapshot WorldSnapshot
	LogEvents     []trace.Event
}

type ActorSnapshot struct {
	ID                   types.ActorID
	Name                 string
	HP                   int
	MaxHP                int
	XP                   int
	Dead                 bool
	Weapon               WeaponSnapshot
	Armor                ArmorSnapshot
	Groups               []types.GroupKey
	PreparedSpells       []types.PreparedSpellEntry
	Effects              []types.Effect
	TurnBudget           types.TurnBudget
	SpellSlots           [10]int
	ActivateableFeatures []FeatureSnapshot
	Classes              []ClassSnapshot
	Inventory            []InventoryItem
	Stats                types.Stats
	Species              types.SpeciesKey
}

type InventoryItem struct {
	ID       types.ItemInstanceID
	Name     string
	Category types.ItemCategory
	Equipped bool
}

type WeaponSnapshot struct {
	Name        string
	RangeNormal types.DistanceFeet
	RangeLong   types.DistanceFeet
	DamageDice  dice.Dice
	BaseDamage  int
	ToHit       int
	TargetSpec  targeting.TargetSpec
}

type ArmorSnapshot struct {
	Name string
	AC   int
}

type FeatureSnapshot struct {
	ID          types.FeatureInstanceID
	Name        string
	Key         types.FeatureKey
	Description string
}

type ClassSnapshot struct {
	Name      string
	Key       types.ClassKey
	Level     int
	Resources map[types.ResourceKey]int
}

type WorldSnapshot struct {
	Spec     types.WorldGenerationSpec
	ActorPos map[types.ActorID]types.Pos
	Occupant map[types.Pos]types.ActorID
}

type CombatSnapshot struct {
	Order   []types.ActorID
	Current types.ActorID
	Round   int
}

type ExplorationSnapshot struct {
	Order   []types.ActorID
	Current types.ActorID
}

func (g *Game) Snapshot() Snapshot {
	mas := make(map[types.ActorID]ActorSnapshot)
	w := g.state.World
	for _, a := range g.state.Actors {
		effects := make([]types.Effect, 0, len(a.Effects()))
		for _, e := range a.Effects() {
			effects = append(effects, *e)
		}
		as := ActorSnapshot{
			ID:             a.ID(),
			Name:           a.Name(),
			HP:             a.HP(),
			MaxHP:          a.MaxHP(),
			XP:             a.XP(),
			Dead:           a.IsDead(),
			Groups:         []types.GroupKey{},
			PreparedSpells: a.PreparedSpellEntries(),
			Effects:        effects,
			TurnBudget:     a.TurnBudget(),
			SpellSlots:     a.SpellSlotsRemaining(),
			Stats:          a.Stats(),
			Species:        a.Species(),
		}
		if wpn := a.EquippedWeapon(); wpn != nil {
			ws := WeaponSnapshot{
				Name:       wpn.Name(),
				DamageDice: wpn.RollDamage(),
				BaseDamage: wpn.BaseDamage(),
				ToHit:      wpn.ToHit(),
			}
			ws.RangeNormal, ws.RangeLong = wpn.Range()
			ws.TargetSpec = wpn.TargetSpec()
			as.Weapon = ws
		}
		if armr := a.EquippedArmor(); armr != nil {
			ars := ArmorSnapshot{
				Name: armr.Name(),
				AC:   armr.AC(),
			}
			as.Armor = ars
		}
		eq := a.Equipment()
		for _, itemPtr := range a.Inventory() {
			if itemPtr == nil {
				continue
			}
			itm := *itemPtr
			equipped := (eq.Weapon != nil && *eq.Weapon == itm.ID()) ||
				(eq.Armor != nil && *eq.Armor == itm.ID()) ||
				(eq.Shield != nil && *eq.Shield == itm.ID())
			as.Inventory = append(as.Inventory, InventoryItem{
				ID:       itm.ID(),
				Name:     itm.Name(),
				Category: itm.Type(),
				Equipped: equipped,
			})
		}
		for _, g := range a.Groups() {
			as.Groups = append(as.Groups, g.Key())
		}
		for ck, cp := range a.Classes() {
			spec, ok := registry.GlobalRegistry.Classes.Get(ck)
			if !ok {
				continue
			}

			cs := ClassSnapshot{
				Name:  spec.Name,
				Key:   ck,
				Level: cp.Level,
			}
			as.Classes = append(as.Classes, cs)
		}
		for _, f := range hooks.Of[hooks.Activatable](a.Hooks()) {
			if resolve.CanActivate(a, f) != nil {
				continue
			}
			spec := f.ActivationSpec(a)
			as.ActivateableFeatures = append(as.ActivateableFeatures, FeatureSnapshot{ID: f.ID(), Description: spec.Description, Name: spec.Name})
		}
		mas[a.ID()] = as
	}
	logs := []trace.Event{}
	for _, e := range g.capture.Events {
		if e.SendToBridge() {
			logs = append(logs, e)
		}
	}
	g.capture.Reset()
	s := Snapshot{
		Actors:        mas,
		WorldSnapshot: WorldSnapshot{Spec: g.state.WorldSpec, ActorPos: maps.Clone(w.ActorPos), Occupant: maps.Clone(w.Occupant)},
		LogEvents:     logs,
		Mode:          g.mode,
	}
	switch g.mode {
	case CombatMode:
		s.Combat = CombatSnapshot{
			Order:   g.combat.order,
			Current: g.combat.order[g.combat.index],
			Round:   g.combat.round,
		}
	case ExplorationMode:
		g.sink.Emit(&trace.EventRaw{
			Lvl:  trace.Debug,
			Scp:  "snapshot.Snapshot()",
			Name: "build CombatMode snap",
		})
		s.Exploration = ExplorationSnapshot{
			Order:   g.exploration.order,
			Current: g.exploration.order[g.exploration.index],
		}
	}
	return s
}
