package types

// ControllerOption is one thing an actor could do, as the controller shows it
// to whoever is choosing: an action, end turn or a piece of equipment on their
// turn, or a reaction in a window. Unavailable is empty when the option can be
// chosen; otherwise it is the player-facing reason it can't. A spell option is
// one prepared entry: its Spell, in the Class that prepared it, so the chooser
// knows to pick a slot.
type ControllerOption struct {
	ID          OptionID
	Kind        OptionKind
	Action      ActionType
	FeatureID   FeatureInstanceID
	Item        ItemInstanceID
	Cost        ActionCost
	Class       ClassKey
	Description string
	Name        string
	Spell       SpellKey
	Unavailable string
}

// OptionID names one option in the list the server sent, so the choice sent
// back is matched to the server's own copy. Zero is no option.
type OptionID int

// OptionKind says which intent the controller builds from an option. It is
// separate from the option's Action, which is the SRD action and is zero when
// the option is not one.
type OptionKind int

const (
	OptionMove OptionKind = iota + 1
	OptionAttack
	OptionCast
	OptionActivate
	OptionEndTurn
	OptionEquip
	OptionUnequip
	OptionReact
)

// Available reports whether the option can be chosen.
func (o ControllerOption) Available() bool { return o.Unavailable == "" }

// Choice is what a player sends back for their turn or a reaction window: the
// option picked, as it was sent, and what they chose for it. An attack reads
// Targets[0]; a cast reads Targets, Pos and Level; a move reads Pos; a
// reaction reads Level. A choice whose option ID is zero declines a reaction.
type Choice struct {
	Option  ControllerOption
	Targets []ActorID
	Pos     Pos
	Level   int
}
