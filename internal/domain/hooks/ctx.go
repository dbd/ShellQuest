package hooks

import (
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
)

// ActionCtx holds context for action resolution.
// Uses ActorIdentity (just ID) since action validation only needs actor identification.
type ActionCtx struct {
	Actor types.ActorIdentity // Minimal interface - only needs ID()
	Type  types.ActionType

	ConsumeAction   bool
	ConsumeBonus    bool
	ConsumeReaction bool
	MoveCost        int // Number of movement actions to consume (0 for most, 1 for Move action)

	TargetActor types.ActorID
	TargetPos   types.Pos // For movement actions
	Tags        types.Tags

	// For ActionActivate
	ActivationKey types.FeatureInstanceID // Which ability/power to activate
	SelectionKey  string                  // For choice features (subclass, feat, etc.)

	// For ActionCast
	SpellKey     string               // types.SpellKey (string to avoid import cycle)
	SpellLevel   int                  // Slot level for upcast
	SpellSource  types.SpellSourceKey // Which spellcasting source
	SpellTargets []types.ActorID      // For multi-target spells

	Cancel       bool
	CancelReason string
}

// AttackCtx holds context for attack resolution.
// Uses types.AttackerProgressor (Attacker + Progressor) for features that may need class level.
// Uses types.Defender (ID, IsDead, TakeDamage) for the target.
type AttackCtx struct {
	Attacker types.AttackerProgressor // Composes Attacker + Progressor (features may need ClassLevel)
	Defender types.Defender           // Minimal interface - ID(), IsDead(), TakeDamage()
	Tags     types.Tags
	Rng      rand.RNG

	// ActionID for correlating this attack with subsequent damage events
	ActionID uint64

	// Control flags
	Cancel       bool
	CancelReason string

	// Modifiers
	HitBonus     int
	ExtraAttacks int
	Advantage    bool
	Disadvantage bool

	// Result
	RollTotal int
	Hit       bool
	RawRoll   int
	Natural20 bool

	// Extensibility for features to pass data
	Data map[string]interface{}
}

// DamageCtx holds context for damage resolution.
// Uses types.AttackerProgressor (Attacker + Progressor) for features that scale by class level.
type DamageCtx struct {
	Attacker types.AttackerProgressor // Composes Attacker + Progressor (for scaling features)
	Defender types.Defender           // Minimal interface - ID(), IsDead(), TakeDamage()
	Tags     types.Tags
	Rng      rand.RNG

	BaseDamage int
	Damage     int

	// Control flags
	Cancel       bool
	ConvertTo    types.DamageType
	Advantage    bool
	Disadvantage bool

	// Result
	ActualDamage int
	Natural20    bool

	// Custom data
	Data map[string]interface{}
}

// TurnCtx holds context for turn events.
// Uses TurnActor (ID, BaseMove) for movement calculation.
type TurnCtx struct {
	Actor              TurnActor // Minimal interface - ID(), BaseMove()
	Turn               int
	MovePoints         types.DistanceTiles // Movement distance remaining in tiles (BaseMove / 5 for feet to tiles)
	ActionPoints       int
	AttackActionPoints int
	BonusActionPoints  int
	CanAct             bool
	CanReact           bool
	CanMove            bool
}

// RestCtx holds context for rest events.
// Uses ActorIdentity (just ID) since rest only needs actor identification.
type RestCtx struct {
	Actor    types.ActorIdentity // Minimal interface - only needs ID()
	LongRest bool
}

// KillCtx holds context for kill events.
// Uses ActorIdentity (just ID) for both killer and victim.
type KillCtx struct {
	Killer types.ActorIdentity // Minimal interface - only needs ID()
	Victim types.ActorIdentity // Minimal interface - only needs ID()
}

// TargetCtx holds context for target validation.
// Used by BeforeTarget hook to allow features to block targeting.
type TargetCtx struct {
	Source types.ActorIdentity // Who is targeting
	Target types.ActorIdentity // Who is being targeted

	// Control flags
	Cancel       bool
	CancelReason string
}

// Constructor functions

func NewActionCtx(a types.ActorIdentity, actionType types.ActionType) *ActionCtx {
	return &ActionCtx{
		Actor: a,
		Type:  actionType,
		Tags:  make(types.Tags),
	}
}

func NewAttackCtx(attacker types.AttackerProgressor, defender types.Defender, rng rand.RNG) *AttackCtx {
	return &AttackCtx{
		Attacker: attacker,
		Defender: defender,
		Tags:     make(types.Tags),
		Rng:      rng,
		Data:     make(map[string]interface{}),
	}
}

func NewDamageCtx(attacker types.AttackerProgressor, defender types.Defender, baseDamage int, rng rand.RNG) *DamageCtx {
	return &DamageCtx{
		Attacker:   attacker,
		Defender:   defender,
		Tags:       make(types.Tags),
		Rng:        rng,
		BaseDamage: baseDamage,
		Damage:     baseDamage,
		Data:       make(map[string]interface{}),
	}
}

func NewDamageCtxFromAttack(attackCtx *AttackCtx, baseDamage int) *DamageCtx {
	ctx := NewDamageCtx(attackCtx.Attacker, attackCtx.Defender, baseDamage, attackCtx.Rng)
	ctx.Advantage = attackCtx.Advantage
	ctx.Disadvantage = attackCtx.Disadvantage
	ctx.Natural20 = attackCtx.Natural20
	ctx.Tags = attackCtx.Tags
	for k, v := range attackCtx.Data {
		ctx.Data[k] = v
	}
	return ctx
}

func NewTurnCtx(a TurnActor, turn int) *TurnCtx {
	// Calculate movement in tiles from BaseMove (feet)
	// Standard: 30 feet = 6 tiles (5 feet per tile)
	return &TurnCtx{
		Actor:              a,
		Turn:               turn,
		MovePoints:         types.ToTiles(a.BaseMove()), // Movement distance in tiles
		ActionPoints:       1,
		AttackActionPoints: 0,
		BonusActionPoints:  1,
		CanAct:             true,
		CanReact:           true,
		CanMove:            true,
	}
}

func NewRestCtx(a types.ActorIdentity, longRest bool) *RestCtx {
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

// FromCommand builds an ActionCtx from a game command
// This centralizes the command -> context conversion logic
func FromCommand(a types.ActorIdentity, cmd interface{}) *ActionCtx {
	// This is a placeholder - actual implementation depends on Command structure
	// For now, return basic context
	actx := NewActionCtx(a, types.ActionMove) // Will be overridden

	// Type assertion to get command details
	// In real implementation, cmd would be a concrete type with Type, Target, TargetPos fields

	return actx
}
