package types

import "fmt"

type ActionType int

const (
	ActionAttack ActionType = iota
	ActionCast
	ActionUseItem
	ActionDash
	ActionDisengage
	ActionDodge
	ActionHelp
	ActionHide
	ActionReady
	ActionSearch
	ActionMove
	ActionActivate // Generic activation for abilities/powers
)

// String returns the string representation of an ActionType
func (t ActionType) String() string {
	switch t {
	case ActionAttack:
		return "Attack"
	case ActionCast:
		return "Cast"
	case ActionUseItem:
		return "UseItem"
	case ActionDash:
		return "Dash"
	case ActionDisengage:
		return "Disengage"
	case ActionDodge:
		return "Dodge"
	case ActionHelp:
		return "Help"
	case ActionHide:
		return "Hide"
	case ActionReady:
		return "Ready"
	case ActionSearch:
		return "Search"
	case ActionMove:
		return "Move"
	case ActionActivate:
		return "Activate"
	default:
		return "Unknown"
	}
}

type ActionCost int

const (
	CostAction ActionCost = iota + 1
	CostBonusAction
	CostReaction
	CostMovement
	CostAttack
	CostFree
)

// ToString returns the stable name used in content and saves
func (c ActionCost) ToString() string {
	switch c {
	case CostAction:
		return "action"
	case CostBonusAction:
		return "bonus_action"
	case CostReaction:
		return "reaction"
	case CostMovement:
		return "movement"
	case CostAttack:
		return "attack"
	case CostFree:
		return "free"
	default:
		return "unknown"
	}
}

func ActionCostFromString(s string) (ActionCost, error) {
	switch s {
	case "action":
		return CostAction, nil
	case "bonus_action":
		return CostBonusAction, nil
	case "reaction":
		return CostReaction, nil
	case "movement":
		return CostMovement, nil
	case "attack":
		return CostAttack, nil
	case "free":
		return CostFree, nil
	default:
		return 0, fmt.Errorf("unknown action cost %q", s)
	}
}

func (c ActionCost) MarshalText() ([]byte, error) {
	return []byte(c.ToString()), nil
}

func (c *ActionCost) UnmarshalText(text []byte) error {
	cost, err := ActionCostFromString(string(text))
	if err != nil {
		return err
	}
	*c = cost
	return nil
}

type TurnBudget struct {
	ActionsUsed     int
	AttacksUsed     int
	BonusActionUsed bool
	ReactionUsed    bool
	MovementUsed    DistanceTiles
}
