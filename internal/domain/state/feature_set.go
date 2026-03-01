package state

import (
	"sort"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// FeatureSet holds features with pre-indexed hook slices for performance
//type Feature interface {
//    Type() TypeKey
//    ID() types.FeatureInstanceID
//    Name() string
//    Priority() int // higher runs first, default 0
//}

type FeatureSet struct {
	All []feature.Feature
	// Action hooks
	BeforeAction []hooks.BeforeAction
	AfterAction  []hooks.AfterAction

	// Combat hooks (defined in hooks package to avoid cycles)
	BeforeAttack []hooks.BeforeAttack
	OnHit        []hooks.OnHit
	ModifyDamage []hooks.ModifyDamage
	BeforeDamage []hooks.BeforeDamage
	AfterDamage  []hooks.AfterDamage

	// Turn hooks
	OnTurnStart      []hooks.OnTurnStart
	OnTurnEnd        []hooks.OnTurnEnd
	ModifyTurnBudget []hooks.ModifyTurnBudget

	// Targeting hooks
	BeforeTarget []hooks.BeforeTarget

	// Activation hooks (for abilities/powers)
	Activatables []hooks.Activatable
}

// Add adds a feature to the set
func (fs *FeatureSet) Add(f feature.Feature) {
	fs.All = append(fs.All, f)
	fs.Rebuild()
}

// Remove removes a feature by its instance ID
func (fs *FeatureSet) Remove(id types.FeatureInstanceID) bool {
	for i, f := range fs.All {
		if f.ID() == id {
			fs.All = append(fs.All[:i], fs.All[i+1:]...)
			fs.Rebuild()
			return true
		}
	}
	return false
}

// Rebuild re-indexes all hook slices (call after bulk modifications)
// func (fs *FeatureSet) Rebuild() {
//     // Clear existing caches
//     fs.BeforeAction = fs.BeforeAction[:0]
//     fs.AfterAction = fs.AfterAction[:0]
//     fs.BeforeAttack = fs.BeforeAttack[:0]
//     fs.OnHit = fs.OnHit[:0]
//     fs.ModifyDamage = fs.ModifyDamage[:0]
//     fs.BeforeDamage = fs.BeforeDamage[:0]
//     fs.AfterDamage = fs.AfterDamage[:0]
//     fs.OnTurnStart = fs.OnTurnStart[:0]
//     fs.OnTurnEnd = fs.OnTurnEnd[:0]
//     fs.ModifyTurnBudget = fs.ModifyTurnBudget[:0]
//     fs.BeforeTarget = fs.BeforeTarget[:0]
//     fs.Activatables = fs.Activatables[:0]
//
//     // Rebuild all indices via type assertions
//     for _, f := range fs.All {
//         // Action hooks
//         if h, ok := f.(hooks.BeforeAction); ok {
//             fs.BeforeAction = append(fs.BeforeAction, h)
//         }
//         if h, ok := f.(hooks.AfterAction); ok {
//             fs.AfterAction = append(fs.AfterAction, h)
//         }
//
//         // Combat hooks
//         if h, ok := f.(hooks.BeforeAttack); ok {
//             fs.BeforeAttack = append(fs.BeforeAttack, h)
//         }
//         if h, ok := f.(hooks.OnHit); ok {
//             fs.OnHit = append(fs.OnHit, h)
//         }
//         if h, ok := f.(hooks.ModifyDamage); ok {
//             fs.ModifyDamage = append(fs.ModifyDamage, h)
//         }
//         if h, ok := f.(hooks.BeforeDamage); ok {

// Has checks if a feature with the given instance ID exists
func (fs *FeatureSet) Has(id types.FeatureInstanceID) bool {
	for _, f := range fs.All {
		if f.ID() == id {
			return true
		}
	}
	return false
}

// SortByPriority sorts features by Priority() (higher first), then by insertion order
func SortByPriority(features []feature.Feature) {
	if len(features) <= 1 {
		return
	}

	// Sort features by priority (descending)
	sort.SliceStable(features, func(i, j int) bool {
		return features[i].Priority() > features[j].Priority()
	})
}
