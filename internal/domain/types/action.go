package types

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

type TurnBudget struct {
	ActionsUsed     int
	AttacksUsed     int
	BonusActionUsed bool
	ReactionUsed    bool
	MovementUsed    DistanceTiles
}
