package state

import (
	"github.com/dbd/ShellQuest/internal/domain/effect"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type Actor struct {
	id   types.ActorID
	name string

	// Player stats before mods/bonuses
	baseStats types.Stats

	hp            int
	maxHp         int
	baseMoveSpeed types.DistanceFeet

	classes []ClassProgress

	spellSlotState types.SpellSlotState

	features *feature.Manager
	effects  *effect.Manager

	allegiance types.Allegiance
}

// Informational

func (a *Actor) ID() types.ActorID {
	return a.id
}

func (a *Actor) HP() int {
	return a.hp
}

func (a *Actor) MaxHP() int {
	return a.maxHp
}

func (a *Actor) HasFeature(f types.FeatureInstanceID) bool {
	return a.features.Has(f)
}

func (a *Actor) HasEffect(e types.EffectType) bool {
	return a.effects.Has(e)
}

func (a *Actor) Features() feature.Manager {
	return *a.features
}

func (a *Actor) Effects() effect.Manager {
	return *a.effects
}

func (a *Actor) IsDead() bool {
	return a.hp <= 0
}

func (a *Actor) Stats() types.Stats {
	return a.baseStats
}

// Modifiers

func (a *Actor) applyDamage(amount int) {
	a.hp -= amount
}

func (a *Actor) addFeature(f feature.Feature) {
	a.features.Add(f)
}

func (a *Actor) removeFeature(f types.FeatureInstanceID) bool {
	return a.features.Remove(f)
}

func (a *Actor) addEffect(e types.Effect) error {
	return a.effects.Add(&e)
}

func (a *Actor) removeEffect(e types.EffectType) int {
	return a.effects.Remove(e)
}

func (a *Actor) tickEffects() []types.Effect {
	return a.effects.Tick()
}
