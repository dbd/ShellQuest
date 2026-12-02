package targeting

import (
	"fmt"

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

// ToString returns the stable name used in content and saves
func (m TargetMode) ToString() string {
	switch m {
	case TargetNone:
		return "none"
	case TargetSelf:
		return "self"
	case TargetActor:
		return "actor"
	case TargetMultiActor:
		return "multi_actor"
	case TargetTile:
		return "tile"
	case TargetArea:
		return "area"
	default:
		return "unknown"
	}
}

func TargetModeFromString(s string) (TargetMode, error) {
	switch s {
	case "none":
		return TargetNone, nil
	case "self":
		return TargetSelf, nil
	case "actor":
		return TargetActor, nil
	case "multi_actor":
		return TargetMultiActor, nil
	case "tile":
		return TargetTile, nil
	case "area":
		return TargetArea, nil
	default:
		return TargetNone, fmt.Errorf("unknown target mode %q", s)
	}
}

func (m TargetMode) MarshalText() ([]byte, error) {
	return []byte(m.ToString()), nil
}

func (m *TargetMode) UnmarshalText(text []byte) error {
	mode, err := TargetModeFromString(string(text))
	if err != nil {
		return err
	}
	*m = mode
	return nil
}
