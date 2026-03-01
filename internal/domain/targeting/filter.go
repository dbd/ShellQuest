package targeting

// TargetFilter defines what types of targets are valid
type Filter int

const (
	FilterHostile  Filter = 1 << iota // Target enemies
	FilterFriendly                    // Target allies
	FilterNeutral
	FilterSelf // Can target self
	FilterDead // Can target dead actors
)

// Common filter combinations
const (
	FilterEnemies = FilterHostile
	FilterAllies  = FilterFriendly | FilterSelf
	FilterAny     = FilterHostile | FilterFriendly | FilterNeutral | FilterSelf
)

func (f Filter) Allows(relation Relation) bool {
	switch relation {
	case RelationSelf:
		return f&FilterSelf != 0
	case RelationFriendly:
		return f&FilterFriendly != 0
	case RelationHostile:
		return f&FilterHostile != 0
	case RelationNeutral:
		return f&FilterNeutral != 0
	default:
		return false
	}
}

// AllowsDead returns true if filter permits targeting dead actors
func (f Filter) AllowsDead() bool {
	return f&FilterDead != 0
}

// Relation represents the relationship between source and target
type Relation int

const (
	RelationUnknown Relation = iota
	RelationSelf
	RelationFriendly
	RelationHostile
	RelationNeutral
)
