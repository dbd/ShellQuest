package targeting

import (
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
)

// TargetMode defines how an activation selects its target
type TargetMode int

const (
	TargetNone TargetMode = iota
	TargetSelf
	TargetActor
	TargetMultiActor
	TargetTile
	TargetArea
)

// TargetSpec defines targeting constraints for an activation
type TargetSpec struct {
	Mode          TargetMode
	RangeNormal   types.DistanceTiles
	RangeLong     types.DistanceTiles
	RequiresLOS   bool
	LOEExempt     bool // Most spells requires a "clear path" (SRD 5.2.1 pg. 106). Dimension door does not
	World         world.World
	Filter        Filter
	AllowDead     bool
	UniqueTargets bool
	AreaSpec      types.AreaSpec
}

type SpecProvider interface {
	TargetSpec() TargetSpec
}
