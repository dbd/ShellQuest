// Package testutil provides test helpers for domain package tests.
package testutil

import "github.com/dbd/ShellQuest/internal/domain/types"

// Actor is a configurable mock satisfying types.Combatant, types.Progressor,
// and types.AttackerProgressor. Use it in tests to avoid depending on state.Actor.
//
// To satisfy interfaces that require additional methods (e.g. resolve.Combatant
// which adds Features()), embed Actor in a thin test-local wrapper.
type Actor struct {
	ActorID   types.ActorID
	BaseStats types.Stats
	HP        int
	MaxHP     int
	Classes   map[types.ClassKey]int
}

func (a *Actor) ID() types.ActorID { return a.ActorID }

func (a *Actor) IsDead() bool { return a.HP <= 0 }

func (a *Actor) ClassLevel(k types.ClassKey) int {
	if a.Classes == nil {
		return 0
	}
	return a.Classes[k]
}

func (a *Actor) Stats() types.Stats { return a.BaseStats }

// Modifier returns the D&D ability modifier for a raw score: (score-10)/2.
func (a *Actor) Modifier(score int) int { return (score - 10) / 2 }
