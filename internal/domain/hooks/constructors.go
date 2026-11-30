package hooks

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// Constructor functions

func NewActionCtx(a types.ActorIdentity, actionType types.ActionType) *ActionCtx {
	return &ActionCtx{
		Actor: a,
		Type:  actionType,
		Tags:  make(types.Tags),
	}
}

func NewAttackCtx(attacker types.AttackerProgressor, defender types.Combatant, rollCtx *roll.Context, rng RNG) *AttackCtx {
	return &AttackCtx{
		Attacker: attacker,
		Defender: defender,
		Tags:     make(types.Tags),
		Rng:      rng,
		Roll:     rollCtx,
	}
}

func NewDamageCtx(attacker types.AttackerProgressor, defender types.Combatant, baseDamage int, rng RNG) *DamageCtx {
	return &DamageCtx{
		Attacker:   attacker,
		Defender:   defender,
		Tags:       make(types.Tags),
		Rng:        rng,
		BaseDamage: baseDamage,
		Data:       make(map[string]interface{}),
	}
}

func NewDamageCtxFromAttack(attackCtx *AttackCtx, baseDamage int) *DamageCtx {
	ctx := NewDamageCtx(attackCtx.Attacker, attackCtx.Defender, baseDamage, attackCtx.Rng)
	ctx.Natural20 = attackCtx.Roll.Natural20
	ctx.Tags = attackCtx.Tags
	return ctx
}

// ReactionLookup finds the actors and positions a ReactionCtx is built from.
type ReactionLookup interface {
	Actor(id types.ActorID) (ReactionActor, bool)
	PosOf(id types.ActorID) (types.Pos, bool)
}

// NewReactionCtx builds reactorID's view of ev. It returns false when ev opens
// no reaction window for that reactor: the event maps to no trigger, the
// reactor is the initiator, or an actor or position can't be found. It only
// maps event fields; rules.Triggered decides whether a trigger matches.
func NewReactionCtx(ev events.Event, reactorID types.ActorID, l ReactionLookup) (*ReactionCtx, bool) {
	rctx := &ReactionCtx{Event: ev, ReactorActorID: reactorID}
	switch e := ev.(type) {
	case events.Move:
		rctx.InitiatorActorID = e.TargetActorID
		rctx.InitiatorFromPos = e.FromPos
	case events.Attack:
		rctx.InitiatorActorID = e.AttackerID
		rctx.OperationID = e.OperationID
		rctx.Roll = e.Roll
	case events.DealDamage:
		rctx.InitiatorActorID = e.AttackerID
	default:
		return nil, false
	}
	if rctx.InitiatorActorID == reactorID {
		return nil, false
	}
	reactor, ok := l.Actor(reactorID)
	if !ok {
		return nil, false
	}
	rctx.Reactor = reactor
	initiator, ok := l.Actor(rctx.InitiatorActorID)
	if !ok {
		return nil, false
	}
	rctx.Initiator = initiator
	if rctx.ReactorPos, ok = l.PosOf(reactorID); !ok {
		return nil, false
	}
	if rctx.InitiatorPos, ok = l.PosOf(rctx.InitiatorActorID); !ok {
		return nil, false
	}
	return rctx, true
}

// NewActivationCtx builds the ActivationCtx for checking and running an
// activation, with Turn filled from the actor's turn budget. It sets no RNG or
// prompter: checking availability needs neither, and the resolver adds them
// before Activate.
func NewActivationCtx(actor Activator) *ActivationCtx {
	budget := actor.TurnBudget()
	return &ActivationCtx{
		Actor: actor,
		Turn: &TurnCtx{
			Actor:        actor,
			UsedAttack:   budget.AttacksUsed > 0,
			UsedMovement: budget.MovementUsed > 0,
		},
	}
}

func NewTurnCtx(a TurnActor, turn int) *TurnCtx {
	// Calculate movement in tiles from BaseMove (feet)
	// Standard: 30 feet = 6 tiles (5 feet per tile)
	return &TurnCtx{
		Actor:              a,
		Turn:               turn,
		MovePoints:         types.ToTiles(a.Movement()), // Movement distance in tiles
		ActionPoints:       1,
		AttackActionPoints: 0,
		BonusActionPoints:  1,
		CanAct:             true,
		CanReact:           true,
		CanMove:            true,
	}
}

func NewRestCtx(a types.Rester, longRest bool) *RestCtx {
	return &RestCtx{
		Actor:    a,
		LongRest: longRest,
	}
}

func NewKillCtx(killer, victim types.ActorIdentity) *KillCtx {
	return &KillCtx{
		Killer: killer,
		Victim: victim,
	}
}
