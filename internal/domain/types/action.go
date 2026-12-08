package types

import "fmt"

type ActionType int

const (
	ActionAttack ActionType = iota + 1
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

// ToString returns the string representation of an ActionType
func (t ActionType) ToString() string {
	switch t {
	case ActionActivate:
		return "activate"
	case ActionAttack:
		return "attack"
	case ActionCast:
		return "cast"
	case ActionUseItem:
		return "use_item"
	case ActionDash:
		return "dash"
	case ActionDisengage:
		return "disengage"
	case ActionDodge:
		return "dodge"
	case ActionHelp:
		return "help"
	case ActionHide:
		return "hide"
	case ActionReady:
		return "ready"
	case ActionSearch:
		return "search"
	case ActionMove:
		return "move"
	default:
		return "unknown"
	}
}

func ActionTypeFromString(s string) (ActionType, error) {
	switch s {
	case ActionActivate.ToString():
		return ActionActivate, nil
	case ActionAttack.ToString():
		return ActionAttack, nil
	case ActionCast.ToString():
		return ActionCast, nil
	case ActionUseItem.ToString():
		return ActionUseItem, nil
	case ActionDash.ToString():
		return ActionDash, nil
	case ActionDisengage.ToString():
		return ActionDisengage, nil
	case ActionDodge.ToString():
		return ActionDodge, nil
	case ActionHelp.ToString():
		return ActionHelp, nil
	case ActionHide.ToString():
		return ActionHide, nil
	case ActionReady.ToString():
		return ActionReady, nil
	case ActionSearch.ToString():
		return ActionSearch, nil
	case ActionMove.ToString():
		return ActionMove, nil
	default:
		return 0, fmt.Errorf("unknown action type %q", s)
	}
}

func (a ActionType) MarshalText() ([]byte, error) {
	return []byte(a.ToString()), nil
}

func (a *ActionType) UnmarshalText(text []byte) error {
	at, err := ActionTypeFromString(string(text))
	if err != nil {
		return err
	}
	*a = at
	return nil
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
	ActionsUsed     []ActionType
	AttacksUsed     int
	BonusActionUsed bool
	ReactionUsed    bool
	MovementUsed    DistanceTiles
}

func (t *TurnBudget) UsedAction(a ActionType) {
	t.ActionsUsed = append(t.ActionsUsed, a)
}

func (t *TurnBudget) ActionCount(a ActionType) int {
	var i int
	for _, ac := range t.ActionsUsed {
		if a == ac {
			i++
		}
	}
	return i
}
