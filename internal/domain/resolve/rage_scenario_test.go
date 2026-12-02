package resolve

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
	"github.com/dbd/ShellQuest/internal/testutil/fixtures"
)

// Rage maintenance scenarios (SRD 5.2.1): Rage lasts through the end of the
// turn it starts on; on each later turn it is extended by an attack roll or a
// Bonus Action, and ends at the end of a turn without one. Turn order isn't
// driven here; each turn starts with an explicit TurnStarted, as AdvanceTurn
// applies it. The Bonus Action extension, with and without a Bonus Action
// left, is covered in activate_test.go.

type rageScene struct {
	t       *testing.T
	s       *state.State
	ctx     Ctx
	barb    *state.Actor
	enemyID types.ActorID
}

// newRageScene places a level 1 Barbarian next to a sturdy enemy. The
// Barbarian carries the given items.
func newRageScene(t *testing.T, itms ...types.Item) *rageScene {
	t.Helper()
	fac, s := newTestState(t)
	barb := addActor(t, fac, s, dummies.Actor().HP(30).Class(types.ClassBarbarian, 1).Inventory(itms...), types.Pos{X: 1, Y: 1})
	enemy := addActor(t, fac, s, dummies.Actor().HP(500), types.Pos{X: 2, Y: 1})
	return &rageScene{t: t, s: s, ctx: stateCtx(s, testutil.FixedRNGVal{Val: 0}), barb: barb, enemyID: enemy.ID()}
}

func (sc *rageScene) startTurn(n int) {
	applyEvents(sc.s, []events.Event{events.TurnStarted{ActorID: sc.barb.ID(), TurnNumber: n}})
}

func (sc *rageScene) rage() {
	sc.t.Helper()
	route(sc.t, sc.s, sc.ctx, intent.IntentActivate{
		TargetActorID:     sc.barb.ID(),
		FeatureInstanceID: featureID(sc.t, sc.barb, types.FeatureRage),
	})
	if !sc.raging() {
		sc.t.Fatal("Rage did not start")
	}
}

func (sc *rageScene) attack() {
	sc.t.Helper()
	route(sc.t, sc.s, sc.ctx, intent.IntentAttack{AttackerID: sc.barb.ID(), DefenderID: sc.enemyID, Cost: []types.ActionCost{types.CostAction, types.CostAttack}})
}

// opportunityAttack is the attack an Opportunity Attack grants: the reaction
// paid, so it has no cost.
func (sc *rageScene) opportunityAttack() {
	sc.t.Helper()
	route(sc.t, sc.s, sc.ctx, intent.IntentAttack{AttackerID: sc.barb.ID(), DefenderID: sc.enemyID})
}

func (sc *rageScene) endTurn() {
	sc.t.Helper()
	route(sc.t, sc.s, sc.ctx, intent.IntentEndTurn{TargetActorID: sc.barb.ID()})
}

func (sc *rageScene) raging() bool { return sc.barb.HasEffect(types.EffectRaging) }

// TestRageScenario_Maintenance: Rage survives the turn it starts on without an
// attack, survives a later turn with an attack, and ends after a turn without
// one.
func TestRageScenario_Maintenance(t *testing.T) {
	sc := newRageScene(t)

	sc.startTurn(1)
	sc.rage()
	sc.endTurn()
	if !sc.raging() {
		t.Fatal("turn 1: Rage must last through the end of the turn it starts on")
	}

	sc.startTurn(2)
	sc.attack()
	sc.endTurn()
	if !sc.raging() {
		t.Fatal("turn 2: an attack must extend Rage")
	}

	sc.startTurn(3)
	sc.endTurn()
	if sc.raging() {
		t.Fatal("turn 3: Rage must end after a turn without an attack")
	}
}

// TestRageScenario_OpportunityAttackDoesNotExtend: an opportunity attack on an
// enemy's turn doesn't count toward the Barbarian's next turn.
func TestRageScenario_OpportunityAttackDoesNotExtend(t *testing.T) {
	sc := newRageScene(t)

	sc.startTurn(1)
	sc.rage()
	sc.endTurn()

	// Enemy's turn: the Barbarian makes an opportunity attack.
	sc.opportunityAttack()

	sc.startTurn(2)
	sc.endTurn()
	if sc.raging() {
		t.Fatal("an opportunity attack on an enemy's turn must not extend Rage")
	}
}

// TestRageScenario_ArmorWhileRaging: equipping Heavy armor ends Rage at once,
// without waiting for the end of the turn; Light armor doesn't.
func TestRageScenario_ArmorWhileRaging(t *testing.T) {
	cases := []struct {
		name       string
		tmpl       *types.ItemTemplate
		wantRaging bool
	}{
		{"heavy ends rage", fixtures.TemplatePlate(), false},
		{"light keeps rage", fixtures.TemplateLeather(), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a, err := items.NewArmor(*tc.tmpl)
			if err != nil {
				t.Fatalf("NewArmor: %v", err)
			}
			sc := newRageScene(t, a)
			sc.startTurn(1)
			sc.rage()

			route(t, sc.s, sc.ctx, intent.IntentEquip{TargetActorID: sc.barb.ID(), ItemInstanceID: a.ID()})

			if sc.barb.EquippedArmor() == nil || sc.barb.EquippedArmor().ID() != a.ID() {
				t.Fatal("armor was not equipped")
			}
			if sc.raging() != tc.wantRaging {
				t.Errorf("raging = %v, want %v", sc.raging(), tc.wantRaging)
			}
		})
	}
}
