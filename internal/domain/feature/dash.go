package feature

import (
	"errors"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// Dash is the Dash action. Activating it spends the action; for the rest of
// the turn it covers up to the owner's speed in tiles beyond base movement.
// used counts the tiles it has covered.
type Dash struct {
	id        types.FeatureInstanceID
	activated bool
	used      types.DistanceTiles
}

var (
	_ hooks.Activatable         = (*Dash)(nil)
	_ hooks.ModifyMovementUsage = (*Dash)(nil)
	_ hooks.OnEvent             = (*Dash)(nil)
)

// NewDash creates a new Dash feature instance.
func NewDash() *Dash {
	return &Dash{id: types.NewFeatureInstanceID()}
}

func (f *Dash) Type() types.FeatureKey      { return types.FeatureDash }
func (f *Dash) ID() types.FeatureInstanceID { return f.id }
func (f *Dash) Name() string                { return "Dash" }

func (f *Dash) ActivationSpec(types.ActorIdentity) hooks.ActivationSpec {
	return hooks.ActivationSpec{
		Key:  f.id,
		Name: f.Name(),
		Cost: types.CostAction,
		Target: targeting.TargetSpec{
			Mode:   targeting.TargetSelf,
			Filter: targeting.FilterSelf,
		},
		Description: "Gain extra movement equal to your speed this turn",
		Tags:        types.Tags{},
	}
}

// CanActivate refuses a second Dash in the same turn: its Use would be
// counted as a covered tile.
func (f *Dash) CanActivate(*hooks.ActivationCtx) error {
	if f.activated {
		return errors.New("already dashing this turn")
	}
	return nil
}

func (f *Dash) Activate(*hooks.ActivationCtx) (hooks.ActivationResult, error) {
	return hooks.ActivationResult{Cost: types.CostAction}, nil
}

// Use is called for the activation and for each tile covered: the first sets
// activated, the rest count the tiles.
func (f *Dash) Use(*hooks.UseCtx) {
	if !f.activated {
		f.activated = true
		return
	}
	f.used++
}

// ModifyMovementUsage covers the next tile once Dash is activated and base
// movement is spent, until it has covered the owner's speed.
func (f *Dash) ModifyMovementUsage(ctx *hooks.TurnCtx) bool {
	speed := ctx.Actor.Movement().Tiles()
	return f.activated && ctx.Budget.MovementUsed >= speed && f.used < speed
}

// OnEvent resets Dash when the owner's turn starts.
func (f *Dash) OnEvent(ctx *hooks.EventCtx) []events.Event {
	if ev, ok := ctx.Event.(events.TurnStarted); ok && ev.ActorID == ctx.Owner.ID() {
		f.activated = false
		f.used = 0
	}
	return nil
}

func (f *Dash) ToParams() types.Params {
	return types.Params{
		"id": {
			Default: uint64(0),
			Hint:    types.HintID,
			Get:     func() any { return uint64(f.id) },
			Set: func(v any) {
				id := types.FeatureInstanceID(v.(uint64))
				if id == types.InvalidFeatureInstanceID {
					id = types.NewFeatureInstanceID()
				}
				f.id = id
			},
		},
		"activated": {
			Default: false,
			Hint:    types.HintBool,
			Get:     func() any { return f.activated },
			Set:     func(v any) { f.activated = v.(bool) },
		},
		"used": {
			Default: 0,
			Hint:    types.HintInt,
			Get:     func() any { return int(f.used) },
			Set:     func(v any) { f.used = types.DistanceTiles(v.(int)) },
		},
	}
}
