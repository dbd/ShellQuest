package resolve_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/resolve"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
)

// fixedRNG returns a constant for every roll.
type fixedRNG struct{ val int }

func (f fixedRNG) Roll(_ int) int { return f.val }

// resolveActor wraps testutil.Actor to satisfy resolve.Combatant (adds Features()).
type resolveActor struct{ *testutil.Actor }

func (r resolveActor) Features() feature.Manager { return feature.Manager{} }

func makeCtx(rng resolve.RNG, actors map[types.ActorID]resolve.Combatant) resolve.Ctx {
	return resolve.Ctx{
		RNG: rng,
		ActorLookup: func(id types.ActorID) (resolve.Combatant, bool) {
			a, ok := actors[id]
			return a, ok
		},
	}
}

func newResolveActor(id types.ActorID, stats types.Stats) resolveActor {
	return resolveActor{&testutil.Actor{ActorID: id, BaseStats: stats}}
}

// TestResolveAttackIntent_Hit verifies that a hit produces Attack + DamageDealt.
func TestResolveAttackIntent_Hit(t *testing.T) {
	attackerID := types.ActorID(1)
	defenderID := types.ActorID(2)

	// STR 10 → +0 attack mod; DEX 10 → AC 10; roll 20 = natural 20, always hits.
	ctx := makeCtx(fixedRNG{20}, map[types.ActorID]resolve.Combatant{
		attackerID: newResolveActor(attackerID, types.Stats{Str: 10}),
		defenderID: newResolveActor(defenderID, types.Stats{Dex: 10}),
	})

	evts, err := resolve.ResolveAttackIntent(ctx, intent.IntentAttack{
		AttackerID: attackerID,
		DefenderID: defenderID,
		BaseDamage: 5,
		DamageType: types.DamageSlashing,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(evts) != 2 {
		t.Fatalf("want 2 events, got %d: %v", len(evts), evts)
	}

	atk, ok := evts[0].(events.Attack)
	if !ok {
		t.Fatalf("evts[0]: want Attack, got %T", evts[0])
	}
	if atk.AttackerID != attackerID || atk.DefenderID != defenderID {
		t.Errorf("Attack IDs: want (%d,%d), got (%d,%d)", attackerID, defenderID, atk.AttackerID, atk.DefenderID)
	}

	dmg, ok := evts[1].(events.DamageDealt)
	if !ok {
		t.Fatalf("evts[1]: want DamageDealt, got %T", evts[1])
	}
	if dmg.Amount != 5 {
		t.Errorf("DamageDealt.Amount: want 5, got %d", dmg.Amount)
	}
	if dmg.DamageType != types.DamageSlashing {
		t.Errorf("DamageDealt.DamageType: want DamageSlashing, got %v", dmg.DamageType)
	}
}

// TestResolveAttackIntent_Miss verifies that a miss produces only Attack.
func TestResolveAttackIntent_Miss(t *testing.T) {
	attackerID := types.ActorID(1)
	defenderID := types.ActorID(2)

	// Roll 1: total = 1 + 0 = 1 < AC 10, miss.
	ctx := makeCtx(fixedRNG{1}, map[types.ActorID]resolve.Combatant{
		attackerID: newResolveActor(attackerID, types.Stats{Str: 10}),
		defenderID: newResolveActor(defenderID, types.Stats{Dex: 10}),
	})

	evts, err := resolve.ResolveAttackIntent(ctx, intent.IntentAttack{
		AttackerID: attackerID,
		DefenderID: defenderID,
		BaseDamage: 5,
		DamageType: types.DamageSlashing,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(evts) != 1 {
		t.Fatalf("want 1 event, got %d: %v", len(evts), evts)
	}
	if _, ok := evts[0].(events.Attack); !ok {
		t.Fatalf("evts[0]: want Attack, got %T", evts[0])
	}
}

// TestResolveAttackIntent_ReduceHP is the end-to-end smoke test:
// resolve → []events.Event → state.Reduce → HP decremented.
func TestResolveAttackIntent_ReduceHP(t *testing.T) {
	attackerID := types.ActorID(1)
	defenderID := types.ActorID(2)

	// Build real state actors.
	f := state.Factory{}
	s, _ := f.NewState(state.StateConfig{})
	attacker, _ := f.NewActor(state.ActorConfig{ActorID: attackerID, Hp: 20, Maxhp: 20})
	defender, _ := f.NewActor(state.ActorConfig{ActorID: defenderID, Hp: 20, Maxhp: 20})
	s.Actors[attackerID] = attacker
	s.Actors[defenderID] = defender

	// Resolver uses testutil stubs — state.Actor doesn't satisfy resolve.Combatant.
	ctx := makeCtx(fixedRNG{20}, map[types.ActorID]resolve.Combatant{
		attackerID: newResolveActor(attackerID, types.Stats{Str: 10}),
		defenderID: newResolveActor(defenderID, types.Stats{Dex: 10}),
	})

	evts, err := resolve.ResolveAttackIntent(ctx, intent.IntentAttack{
		AttackerID: attackerID,
		DefenderID: defenderID,
		BaseDamage: 7,
		DamageType: types.DamageSlashing,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, e := range evts {
		state.Reduce(s, e)
	}

	def, _ := s.Actor(defenderID)
	if def.HP() != 13 {
		t.Errorf("defender HP: want 13, got %d", def.HP())
	}
}
