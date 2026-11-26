package controller

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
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

// React takes the first offered reaction. With no options it emits nothing.
func (c AIController) React(ctx ControllerCtx, turn TurnCtx, rctx hooks.ReactionCtx, options []types.FeatureInstanceID) error {
	defer ctx.Done()
	if len(options) == 0 {
		return nil
	}
	rpos := turn.State.World.ActorPos[c.actorID]
	ipos := turn.State.World.ActorPos[rctx.InitiatorActorID]
	ctx.Emit(intent.IntentReact{
		ReactorActorID:    c.actorID,
		InitiatorActorID:  rctx.InitiatorActorID,
		ReactorPos:        rpos,
		InitiatorPos:      ipos,
		InitiatorFromPos:  rctx.InitiatorFromPos,
		Trigger:           rctx.Trigger,
		FeatureInstanceID: options[0],
	})
	return nil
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
