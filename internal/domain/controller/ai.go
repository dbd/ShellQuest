package controller

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type AIController struct {
	actorID types.ActorID
}

func NewAI(id types.ActorID) *AIController {
	return &AIController{actorID: id}
}

func (c AIController) ID() types.ActorID         { return c.actorID }
func (c AIController) IsPlayer() bool            { return false }
func (c AIController) Reroll(reason string) bool { return true }

func (c AIController) Act(ctx ControllerCtx, turn TurnCtx) error {
	i, err := c.NextIntent(ctx, turn)
	if err != nil {
		return err
	}
	if i == nil {
		actor := turn.State.Actors[c.actorID]
		et := intent.IntentEndTurn{TargetActorID: c.actorID}
		if actor != nil {
			et.Attacked = actor.TurnBudget().AttacksUsed > 0
			et.Moved = actor.TurnBudget().MovementUsed > types.DistanceTiles(0)
			et.Targeted = turn.LastTargeterID != types.InvalidActorID
		}
		i = et
	}
	ctx.Emit(i)
	ctx.Done()
	return nil
}

func (c AIController) React(ctx ControllerCtx, turn TurnCtx, rctx hooks.ReactionCtx) error {
	rpos := turn.State.World.ActorPos[c.actorID]
	ipos := turn.State.World.ActorPos[rctx.InitiatorActorID]
	ctx.Emit(intent.IntentReact{
		ReactorActorID:   c.actorID,
		InitiatorActorID: rctx.InitiatorActorID,
		ReactorPos:       rpos,
		InitiatorPos:     ipos,
		InitiatorFromPos: rctx.InitiatorFromPos,
		Trigger:          rctx.Trigger,
	})
	ctx.Done()
	return nil
}

func (c AIController) NextIntent(ctx ControllerCtx, turn TurnCtx) (intent.Intent, error) {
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
	distance := turn.State.World.Distance(aPos, tPos)
	if distance <= 1 {
		return intent.IntentAttack{
			AttackerID: c.actorID,
			DefenderID: target.ID(),
		}, nil
	}
	if w := actor.EquippedWeapon(); w != nil {
		n, f := w.Range()
		if distance <= n.Tiles() {
			return intent.IntentAttack{
				AttackerID: c.actorID,
				DefenderID: target.ID(),
			}, nil
		}
		if distance <= f.Tiles() {
			return intent.IntentAttack{
				AttackerID:   c.actorID,
				DefenderID:   target.ID(),
				Disadvantage: true,
			}, nil
		}
	}
	return nil, nil
}
