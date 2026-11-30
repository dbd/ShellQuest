package resolve

import (
	"errors"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
)

func TestRoute_UnknownIntent(t *testing.T) {
	_, err := Route(Ctx{}, intent.IntentEffect{})
	if !errors.Is(err, ErrUnknownIntent) {
		t.Errorf("expected ErrUnknownIntent, got %v", err)
	}
}

// TestRoute_ReachesResolver verifies a known intent is dispatched to its resolver:
// the error is the resolver's lookup failure, not ErrUnknownIntent.
func TestRoute_ReachesResolver(t *testing.T) {
	ctx := Ctx{
		TurnActorLookup: func(types.ActorID) (TurnActor, bool) { return nil, false },
	}
	_, err := Route(ctx, intent.IntentEndTurn{TargetActorID: 1})
	if err == nil {
		t.Fatal("expected the resolver's lookup error")
	}
	if errors.Is(err, ErrUnknownIntent) {
		t.Errorf("IntentEndTurn was not routed to its resolver: %v", err)
	}
}

func TestStateCtx_UnknownActor(t *testing.T) {
	_, s := newTestState(t)
	ctx := stateCtx(s, testutil.FixedRNGVal{Val: 10})
	if _, ok := ctx.CombatantLookup(404); ok {
		t.Error("CombatantLookup found an actor that isn't in the state")
	}
	if _, ok := ctx.CasterLookup(404); ok {
		t.Error("CasterLookup found an actor that isn't in the state")
	}
}

// TestRouteDriver_AppliesFollowUps verifies the test driver applies Reduce's
// follow-ups: lethal damage → ActorDied → XP for the hostile attacker.
func TestRouteDriver_AppliesFollowUps(t *testing.T) {
	fac, s := newTestState(t)
	hero := addActor(t, fac, s, dummies.Actor().HP(20).Groups(types.GroupKeyAdventurer), types.Pos{X: 1, Y: 1})
	goblin := addActor(t, fac, s, dummies.Actor().HP(1).CR(1).Groups(types.GroupKeyGoblin), types.Pos{X: 2, Y: 1})

	evts := route(t, s, stateCtx(s, testutil.FixedRNGVal{Val: 20}), intent.IntentAttack{
		AttackerID: hero.ID(),
		DefenderID: goblin.ID(),
		Cost:       []types.ActionCost{types.CostAction, types.CostAttack},
	})

	var dealt bool
	for _, e := range evts {
		if _, ok := e.(events.DealDamage); ok {
			dealt = true
		}
	}
	if !dealt {
		t.Fatalf("attack dealt no damage: %v", evts)
	}
	if !goblin.IsDead() {
		t.Errorf("goblin HP: want <= 0, got %d", goblin.HP())
	}
	if hero.XP() == 0 {
		t.Error("ActorDied follow-up not applied: hero gained no XP")
	}
}
