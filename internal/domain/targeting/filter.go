package targeting

import (
	"encoding/json"
	"fmt"
)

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

// ToStrings returns the stable name of each set flag, in bit order
func (f Filter) ToStrings() []string {
	names := []string{}
	if f&FilterHostile != 0 {
		names = append(names, "hostile")
	}
	if f&FilterFriendly != 0 {
		names = append(names, "friendly")
	}
	if f&FilterNeutral != 0 {
		names = append(names, "neutral")
	}
	if f&FilterSelf != 0 {
		names = append(names, "self")
	}
	if f&FilterDead != 0 {
		names = append(names, "dead")
	}
	return names
}

func FilterFromStrings(names []string) (Filter, error) {
	var f Filter
	for _, name := range names {
		switch name {
		case "hostile":
			f |= FilterHostile
		case "friendly":
			f |= FilterFriendly
		case "neutral":
			f |= FilterNeutral
		case "self":
			f |= FilterSelf
		case "dead":
			f |= FilterDead
		default:
			return 0, fmt.Errorf("unknown target filter %q", name)
		}
	}
	return f, nil
}

// MarshalJSON writes the filter as an array of flag names
func (f Filter) MarshalJSON() ([]byte, error) {
	return json.Marshal(f.ToStrings())
}

func (f *Filter) UnmarshalJSON(data []byte) error {
	var names []string
	if err := json.Unmarshal(data, &names); err != nil {
		return err
	}
	filter, err := FilterFromStrings(names)
	if err != nil {
		return err
	}
	*f = filter
	return nil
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
