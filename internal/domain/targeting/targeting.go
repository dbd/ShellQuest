package targeting

// TargetMode defines how an activation selects its target
type TargetMode int

const (
	TargetNone TargetMode = iota
	TargetSelf
	TargetActor
	TargetTile
	TargetArea
)

// TargetSpec defines targeting constraints for an activation
type TargetSpec struct {
	Mode        TargetMode
	Range       int
	RequiresLOS bool
	Filter      Filter
}
