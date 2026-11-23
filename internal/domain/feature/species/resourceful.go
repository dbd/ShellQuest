package species

import (
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type Resourceful struct {
	id      types.FeatureInstanceID
	actorID types.ActorID
}

func NewResourceful(ctx feature.Ctx) feature.SaveableFeature {
	return &Resourceful{id: ctx.InstanceID(), actorID: ctx.OwnerID}
}

func (f *Resourceful) Type() types.FeatureKey      { return types.FeatureResourceful }
func (f *Resourceful) ID() types.FeatureInstanceID { return f.id }
func (f *Resourceful) Name() string                { return "Resourceful" }
func (f *Resourceful) Priority() int               { return 0 }

func (f *Resourceful) OnRest(ctx *hooks.RestCtx) error {
	if ctx.LongRest {
		ctx.Actor.GrantHeroicInspiration()
	}
	return nil
}

func (f *Resourceful) ToParams() types.Params {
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
		"actorID": {
			Default: uint64(f.actorID),
			Hint:    types.HintID,
			Get:     func() any { return uint64(f.actorID) },
			Set: func(v any) {
				f.actorID = types.ActorID(v.(uint64))
			},
		},
	}
}
