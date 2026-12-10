package rules

import (
	"errors"
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/faction"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

var (
	ActionBlockingEffects = []types.EffectType{
		types.EffectIncapacitated,
		types.EffectParalyzed,
		types.EffectPetrified,
		types.EffectStunned,
		types.EffectUnconscious,
	}
	MovementBlockingEffects = []types.EffectType{
		types.EffectGrappled,
		types.EffectRestrained,
	}
)

type Actor interface {
	Stats() types.Stats
}

type Classer interface {
	Classes() map[types.ClassKey]types.ClassProgress
}

type TurnActor interface {
	TurnBudget() types.TurnBudget
	HasAnyEffect(e []types.EffectType) bool
	IsDead() bool
}

type Mover interface {
	TurnActor
	Movement() types.DistanceFeet
}

// TurnTaker is an actor whose turn budget and covers are both checked.
type TurnTaker interface {
	TurnActor
	hooks.UsageActor
}

type Equipper interface {
	EquippedArmor() items.Armor
	EquippedWeapon() items.Weapon
	EquippedShield() items.Shield
	Stats() types.Stats
}

type Stater interface {
	Stats() types.Stats
	Effects() []*types.Effect
	ProficiencyBonus() int
	Proficiencies() types.Tags
}

type Factioner interface {
	ID() types.ActorID
	Groups() []faction.Group
}

type Targeter interface {
	IsDead() bool
	ID() types.ActorID
	Groups() []faction.Group
}

type Caster interface {
	TurnActor
	SpellSlotsRemaining() [10]int
	TurnBudget() types.TurnBudget
}

type ArmorClassCtx struct {
	HasArmor  bool
	HasShield bool
	Stats     types.Stats
	Base      int
	AC        int
	Bonus     int
}

// AC is actor's armor class. Bonus, such as Shield's, is added to the base or
// to an override such as Unarmored Defense's.
func AC(actor Equipper, actx ArmorClassCtx) int {
	if actx.AC > 0 {
		return actx.AC + actx.Bonus
	}
	var base int
	if actx.Base > 0 {
		base = actx.Base
	} else {
		base = 10
	}
	if actor.EquippedArmor() != nil {
		base = actor.EquippedArmor().AC()
	}
	base += actx.Bonus
	ac := base
	ac += actor.Stats().Modifier(types.Dexterity)
	return ac
}

func AttackBonus(actor Stater, tags types.Tags, proficient bool) int {
	str := Modifier(actor, types.Strength)
	dex := Modifier(actor, types.Dexterity)
	res := str
	if tags.Has(types.WeaponFinesse) && dex > str {
		res = dex
	}
	if tags.Has(types.AttackRanged) {
		res = dex
	}
	if proficient {
		res += actor.ProficiencyBonus()
	}
	return res
}

func Modifier(actor Stater, stat types.Stat) int {
	base := actor.Stats().Modifier(stat)
	for _, e := range actor.Effects() {
		if e.Type != types.EffectGrantedStatModifier {
			continue
		}
		base += e.StatMods.Modifier(stat)
	}
	return base
}

func SavingThrowDC(actor Stater, stat types.Stat) int {
	base := 8
	base += actor.ProficiencyBonus()
	base += Modifier(actor, stat)
	return base
}

func SavingThrowBonus(actor Stater, stat types.Stat) int {
	base := Modifier(actor, stat)
	if IsProficient(actor, stat.SavingThrow()) {
		base += actor.ProficiencyBonus()
	}
	return base
}

func IsProficient(actor Stater, prof types.Tag) bool {
	profs := actor.Proficiencies()
	_, ok := profs[prof]
	return ok
}

func IsProficientWithAny(actor Stater, tags types.Tags) bool {
	profs := actor.Proficiencies()
	for tag := range tags {
		if _, ok := profs[tag]; ok {
			return true
		}
	}
	return false
}

func SpellAttackBonus(actor Stater, stat types.Stat) int {
	// Dupe of SavingThrowBonus but both will later diverge when features that
	// can modify them are implemented.
	base := Modifier(actor, stat)
	base += actor.ProficiencyBonus()
	return base
}

func MaxMovement(actor Mover) types.DistanceFeet {
	return actor.Movement()
}

func MaxActions(actor TurnActor) int {
	base := 1
	if actor.HasAnyEffect([]types.EffectType{types.EffectActionSurging}) {
		base++
	}
	return base
}

func HasAction(actor TurnActor) bool {
	if actor.HasAnyEffect(ActionBlockingEffects) {
		return false
	}
	if MaxActions(actor) < len(actor.TurnBudget().ActionsUsed)+1 {
		return false
	}
	return true
}

// HasAttack reports whether actor can make an attack: a free cover for one,
// such as Extra Attack, or an action left.
func HasAttack(actor TurnTaker) bool {
	if actor.HasAnyEffect(ActionBlockingEffects) {
		return false
	}
	if _, ok := ActionCover(actor, types.ActionAttack); ok {
		return true
	}
	return HasAction(actor)
}

// ActionCover returns the first of actor's features that covers action a now
// at no cost. A cover with a cost is never picked here: paying it is the
// player's choice.
func ActionCover(actor hooks.UsageActor, a types.ActionType) (hooks.ModifyActionUsage, bool) {
	ctx := hooks.NewTurnCtx(actor, 0)
	for _, h := range hooks.Of[hooks.ModifyActionUsage](actor.Hooks()) {
		if h.Cost() == types.CostFree && h.ModifyActionUsage(ctx, a) {
			return h, true
		}
	}
	return nil, false
}

// MovementCover returns the first of actor's features that covers its next
// tile of movement now.
func MovementCover(actor hooks.UsageActor) (hooks.ModifyMovementUsage, bool) {
	ctx := hooks.NewTurnCtx(actor, 0)
	for _, h := range hooks.Of[hooks.ModifyMovementUsage](actor.Hooks()) {
		if h.ModifyMovementUsage(ctx) {
			return h, true
		}
	}
	return nil, false
}

func HasBonusAct(actor TurnActor) bool {
	return !actor.HasAnyEffect(ActionBlockingEffects) && !actor.TurnBudget().BonusActionUsed
}

func HasReaction(actor TurnActor) bool {
	return !actor.HasAnyEffect(ActionBlockingEffects) && !actor.TurnBudget().ReactionUsed
}

// CanPay reports whether the actor's turn budget can pay cost. Free and unset
// costs are always payable; movement is checked where the distance is known.
func CanPay(actor TurnActor, cost types.ActionCost) bool {
	return PayError(actor, cost) == nil
}

// PayError is CanPay with the player-facing reason the cost can't be paid, or
// nil when it can. An actor at 0 hit points can't act or react.
func PayError(actor TurnActor, cost types.ActionCost) error {
	switch cost {
	case types.CostAction, types.CostBonusAction, types.CostReaction:
		if actor.IsDead() {
			return errors.New("can't act at 0 hit points")
		}
		if actor.HasAnyEffect(ActionBlockingEffects) {
			return errors.New("can't act right now")
		}
	}
	switch cost {
	case types.CostAction:
		if !HasAction(actor) {
			return errors.New("no action left this turn")
		}
	case types.CostBonusAction:
		if !HasBonusAct(actor) {
			return errors.New("bonus action already used this turn")
		}
	case types.CostReaction:
		if !HasReaction(actor) {
			return errors.New("reaction already used")
		}
	}
	return nil
}

// HasMovement reports whether actor can move another tile: base movement
// left, or a feature such as Dash that covers the tile.
func HasMovement(actor TurnTaker) bool {
	if actor.HasAnyEffect(ActionBlockingEffects) || actor.HasAnyEffect(MovementBlockingEffects) {
		return false
	}
	if MaxMovement(actor).Tiles() >= actor.TurnBudget().MovementUsed+types.DistanceTiles(1) {
		return true
	}
	_, ok := MovementCover(actor)
	return ok
}

func RelationBetween(source, target Factioner) targeting.Relation {
	if source.ID() == target.ID() {
		return targeting.RelationSelf
	}
	for _, g := range source.Groups() {
		if g.IsHostileTo(target.Groups()) {
			return targeting.RelationHostile
		}
	}
	for _, g := range target.Groups() {
		if g.IsHostileTo(source.Groups()) {
			return targeting.RelationHostile
		}
	}
	return targeting.RelationNeutral
}

func IsHostile(source, target Factioner) bool {
	return RelationBetween(source, target) == targeting.RelationHostile
}

func CanTarget(attacker, target Targeter, spec targeting.TargetSpec) (bool, string) {
	if target.IsDead() && !spec.AllowDead {
		return false, "target is dead"
	}
	if !spec.Filter.Allows(RelationBetween(attacker, target)) {
		return false, "relationship doesn't allow attacks"
	}
	dist := spec.Area.ActorDistance(attacker.ID(), target.ID())
	if dist > spec.RangeLong && dist > spec.RangeNormal {
		return false, "too far away"
	}
	if spec.RequiresLOS {
		aPos, ok := spec.Area.ActorPos[attacker.ID()]
		if !ok {
			return false, "don't know where attacker is in area"
		}
		tPos, ok := spec.Area.ActorPos[target.ID()]
		if !ok {
			return false, "don't know where target is in area"
		}
		if slices.ContainsFunc(aPos.Path(tPos), func(p types.Pos) bool {
			return spec.Area.IsOpaque(p)
		}) {
			return false, "path is blocked and requires los"
		}
	}
	return true, ""
}

func MaxSpellSlots(actor Classer) [10]int {
	effective := 0
	for key, cp := range actor.Classes() {
		spec, ok := registry.GlobalRegistry.Classes.Get(key)
		if !ok {
			continue
		}
		switch spec.SpellcastingProfile.Proficiency {
		case types.FullCaster:
			effective += cp.Level
		case types.HalfCaster:
			effective += (cp.Level + 1) / 2
		}
	}
	if effective <= 0 || effective >= len(types.SpellSlotTable) {
		return [10]int{}
	}
	return types.SpellSlotTable[effective]
}
