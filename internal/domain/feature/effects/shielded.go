package effects

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// Shielded is the feature the Shielded effect spawns: +5 AC until the start of
// its owner's next turn.
type Shielded struct {
	id types.FeatureInstanceID
}

var (
	_ hooks.ModifyAC = (*Shielded)(nil)
	_ hooks.OnEvent  = (*Shielded)(nil)
)

// NewShielded creates a new Shielded feature instance.
func NewShielded(ctx feature.Ctx) feature.Feature {
	return &Shielded{id: ctx.InstanceID()}
}

func (f *Shielded) Type() types.FeatureKey      { return types.FeatureShielded }
func (f *Shielded) ID() types.FeatureInstanceID { return f.id }
func (f *Shielded) Name() string                { return "Shielded" }

// ModifyAC adds Shield's +5.
func (f *Shielded) ModifyAC(actx *hooks.ArmorClassCtx) error {
	actx.Bonus += 5
	return nil
}

// OnEvent ends the effect when its owner's turn starts.
func (f *Shielded) OnEvent(ctx *hooks.EventCtx) []events.Event {
	if ev, ok := ctx.Event.(events.TurnStarted); ok && ev.ActorID == ctx.Owner.ID() {
		return []events.Event{events.ExpireEffect{
			TargetID:         ev.ActorID,
			SpawnedFeatureID: f.id,
			Reason:           "Shield ends at the start of its caster's turn",
		}}
	}
	return nil
}

func (f *Shielded) ToParams() types.Params {
	return types.Params{
		"id": {
			Default: uint64(f.id),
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
	}
}
