package controller

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

type AIController struct {
	actorID types.ActorID
}

func NewAI(id types.ActorID) *AIController {
	return &AIController{actorID: id}
}

func (c AIController) ID() types.ActorID { return c.actorID }
func (c AIController) IsPlayer() bool    { return false }
func (c AIController) Prompt(prompt *types.PromptCtx) {
	prompt.Yes = true
	prompt.Choice = 0
}

func (c AIController) Act(ctx ControllerCtx, turn TurnCtx) error {
	i, err := c.nextIntent(turn)
	if err != nil {
		return err
	}
	if i == nil {
		i = intent.IntentEndTurn{TargetActorID: c.actorID}
	}
	ctx.Emit(i)
	ctx.Done()
	return nil
}

// React takes the first available reaction to ev. A reaction spell is cast as
// the first class with it prepared, at the lowest slot. With none it emits
// nothing.
func (c AIController) React(ctx ControllerCtx, turn TurnCtx, ev events.Event) error {
	defer ctx.Done()
	opt, ok := FirstAvailable(ReactionOptions(turn, ev))
	if !ok {
		return nil
	}
	i := intent.IntentReact{
		ReactorActorID:    c.actorID,
		FeatureInstanceID: opt.ID,
		SpellKey:          opt.Spell,
		Event:             ev,
		SlotLevel:         lowestSlot(turn.State.Actors[c.actorID], opt.Spell),
	}
	if len(opt.Classes) > 0 {
		i.ClassKey = opt.Classes[0]
	}
	ctx.Emit(i)
	return nil
}

// lowestSlot is the AI's choice of slot for a reaction spell: the lowest one
// it has left at or above the spell's level. 0 for anything else.
func lowestSlot(actor *state.Actor, key types.SpellKey) int {
	spec, ok := registry.GlobalRegistry.Spells.Get(key)
	if !ok || spec.Level == 0 {
		return 0
	}
	slots := actor.SpellSlotsRemaining()
	for lvl := spec.Level; lvl < len(slots); lvl++ {
		if slots[lvl] > 0 {
			return lvl
		}
	}
	return 0
}

func (c AIController) nextIntent(turn TurnCtx) (intent.Intent, error) {
	var target *state.Actor
	actor := turn.State.Actors[c.actorID]
	var tPos types.Pos
	targets, err := turn.State.World.ClosestActors(c.actorID)
	if err != nil {
		return nil, err
	}
	for _, targetID := range targets {
		candidate := turn.State.Actors[targetID]
		if candidate.IsDead() {
			continue
		}
		if targeting.FilterEnemies.Allows(rules.RelationBetween(actor, candidate)) {
			target = candidate
			tPos = turn.State.World.ActorPos[targetID]
			break
		}
	}
	if target == nil || actor == nil {
		return nil, nil
	}
	if !rules.HasAction(actor) || !rules.HasAttack(actor) {
		return nil, nil
	}
	aPos, inWorld := turn.State.World.ActorPos[c.actorID]
	if !inWorld {
		return nil, fmt.Errorf("ai actor %v is not placed in the world", c.actorID)
	}
	turn.State.Sink.Emit(&trace.EventRaw{Name: "turn economy",
		Fields: map[string]any{
			"actorID":  actor.ID(),
			"eco":      actor.TurnBudget(),
			"movement": actor.Movement(),
		}})
	attack := intent.IntentAttack{AttackerID: c.actorID, DefenderID: target.ID(), Cost: []types.ActionCost{types.CostAction, types.CostAttack}}
	distance := turn.State.World.Distance(aPos, tPos)
	if distance <= 1 {
		return attack, nil
	}
	if w := actor.EquippedWeapon(); w != nil {
		if _, long := w.Range(); distance <= long.Tiles() {
			return attack, nil
		}
	}
	if rules.HasMovement(actor) {
		path, err := turn.State.World.Path(aPos, tPos)
		if err != nil {
			turn.State.Sink.Emit(trace.ErrorEvent("failed to get path", err))
			return nil, err
		}
		turn.State.Sink.Emit(&trace.EventRaw{Name: "moving",
			Fields: map[string]any{
				"actor": actor.ID(),
				"tpos":  fmt.Sprintf("X:%d, Y:%d", tPos.X, tPos.Y),
				"npos":  fmt.Sprintf("X:%d, Y:%d", path[0].X, path[0].Y),
			}})
		return intent.IntentMove{TargetActorID: actor.ID(), TargetPos: path[0]}, nil
	}
	turn.State.Sink.Emit(&trace.EventRaw{Name: "no more actions",
		Fields: map[string]any{
			"actorID":  actor.ID(),
			"eco":      actor.TurnBudget(),
			"movement": actor.Movement(),
		}})
	return nil, nil
}
