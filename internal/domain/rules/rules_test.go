package rules

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/faction"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	specsclass "github.com/dbd/ShellQuest/internal/domain/specs/class"
	"github.com/dbd/ShellQuest/internal/domain/specs/spell"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
	"github.com/dbd/ShellQuest/internal/testutil"
	"github.com/dbd/ShellQuest/internal/trace"
)

const (
	testClassFull   types.ClassKey = "test.rules.fullcaster"
	testClassHalf   types.ClassKey = "test.rules.halfcaster"
	testSpellAction types.SpellKey = "test.rules.spell.action"
	testSpellBonus  types.SpellKey = "test.rules.spell.bonus"
	testSpellReact  types.SpellKey = "test.rules.spell.reaction"
	testSpellNoCost types.SpellKey = "test.rules.spell.nocost"
)

func init() {
	registry.GlobalRegistry.Classes.MustRegister(specsclass.ClassSpec{
		Key:                 testClassFull,
		SpellcastingProfile: types.SpellcastingProfile{Proficiency: types.FullCaster},
	})
	registry.GlobalRegistry.Classes.MustRegister(specsclass.ClassSpec{
		Key:                 testClassHalf,
		SpellcastingProfile: types.SpellcastingProfile{Proficiency: types.HalfCaster},
	})
	registry.GlobalRegistry.Spells.MustRegister(spell.SpellSpec{
		Key:  testSpellAction,
		Cost: types.CostAction,
	})
	registry.GlobalRegistry.Spells.MustRegister(spell.SpellSpec{
		Key:  testSpellBonus,
		Cost: types.CostBonusAction,
	})
	registry.GlobalRegistry.Spells.MustRegister(spell.SpellSpec{
		Key:  testSpellReact,
		Cost: types.CostReaction,
	})
	registry.GlobalRegistry.Spells.MustRegister(spell.SpellSpec{
		Key: testSpellNoCost,
		// Cost zero — hits the fallthrough return true in CanCast
	})
}

// classer is a local stub for the Classer interface used in MaxSpellSlots tests.
type classer struct {
	classes map[types.ClassKey]types.ClassProgress
}

func (c classer) Classes() map[types.ClassKey]types.ClassProgress { return c.classes }

func actor(stats types.Stats, move types.DistanceFeet, budget types.TurnBudget) *testutil.Actor {
	a := testutil.NewMockActor(0)
	a.WithStats(stats).WithMovement(move).WithTurnBudget(budget)
	return a
}

func TestAC(t *testing.T) {
	data := []struct {
		dex int
		out int
	}{
		{10, 10}, // +0
		{14, 12}, // +2
		{8, 9},   // -1
	}
	for _, d := range data {
		a := actor(types.Stats{Dex: d.dex}, 30, types.TurnBudget{})
		if got := AC(a, ArmorClassCtx{}); got != d.out {
			t.Errorf("AC(dex=%d): expected %d, got %d", d.dex, d.out, got)
		}
	}
}

func TestModifier(t *testing.T) {
	a := actor(types.Stats{Str: 18}, 30, types.TurnBudget{})
	if got := Modifier(a, types.Strength); got != 4 {
		t.Errorf("expected 4, got %d", got)
	}
}

func TestMaxMovement(t *testing.T) {
	a := actor(types.Stats{}, 30, types.TurnBudget{})
	if got := MaxMovement(a); got != 30 {
		t.Errorf("expected 30, got %d", got)
	}
}

func TestMaxActions(t *testing.T) {
	a := actor(types.Stats{}, 30, types.TurnBudget{})
	if got := MaxActions(a); got != 1 {
		t.Errorf("expected 1, got %d", got)
	}
}

func TestMaxAttacks(t *testing.T) {
	a := actor(types.Stats{}, 30, types.TurnBudget{})
	if got := MaxAttacks(a); got != 1 {
		t.Errorf("expected 1, got %d", got)
	}
}

func TestCanAct(t *testing.T) {
	data := []struct {
		budget types.TurnBudget
		out    bool
	}{
		{types.TurnBudget{ActionsUsed: 0}, true},
		{types.TurnBudget{ActionsUsed: 1}, false},
	}
	for _, d := range data {
		a := actor(types.Stats{}, 30, d.budget)
		if got := HasAction(a); got != d.out {
			t.Errorf("CanAct(actionsUsed=%d): expected %t, got %t", d.budget.ActionsUsed, d.out, got)
		}
	}
}

func TestCanAttack(t *testing.T) {
	data := []struct {
		budget types.TurnBudget
		out    bool
	}{
		{types.TurnBudget{AttacksUsed: 0}, true},
		{types.TurnBudget{AttacksUsed: 1}, false},
	}
	for _, d := range data {
		a := actor(types.Stats{}, 30, d.budget)
		if got := HasAttack(a); got != d.out {
			t.Errorf("CanAttack(attacksUsed=%d): expected %t, got %t", d.budget.AttacksUsed, d.out, got)
		}
	}
}

func TestCanBonusAct(t *testing.T) {
	data := []struct {
		budget types.TurnBudget
		out    bool
	}{
		{types.TurnBudget{BonusActionUsed: false}, true},
		{types.TurnBudget{BonusActionUsed: true}, false},
	}
	for _, d := range data {
		a := actor(types.Stats{}, 30, d.budget)
		if got := HasBonusAct(a); got != d.out {
			t.Errorf("CanBonusAct(used=%v): expected %t, got %t", d.budget.BonusActionUsed, d.out, got)
		}
	}
}

func TestCanReact(t *testing.T) {
	data := []struct {
		budget types.TurnBudget
		out    bool
	}{
		{types.TurnBudget{ReactionUsed: false}, true},
		{types.TurnBudget{ReactionUsed: true}, false},
	}
	for _, d := range data {
		a := actor(types.Stats{}, 30, d.budget)
		if got := HasReaction(a); got != d.out {
			t.Errorf("CanReact(used=%v): expected %t, got %t", d.budget.ReactionUsed, d.out, got)
		}
	}
}

func TestCanUseMovement(t *testing.T) {
	// 30 feet = 6 tiles; can move if MovementUsed+1 <= 6
	data := []struct {
		move   types.DistanceFeet
		budget types.TurnBudget
		out    bool
	}{
		{30, types.TurnBudget{MovementUsed: 0}, true},
		{30, types.TurnBudget{MovementUsed: 5}, true},
		{30, types.TurnBudget{MovementUsed: 6}, false},
		{0, types.TurnBudget{MovementUsed: 0}, false},
	}
	for _, d := range data {
		a := actor(types.Stats{}, d.move, d.budget)
		if got := HasMovement(a); got != d.out {
			t.Errorf("CanUseMovement(move=%d, used=%d): expected %t, got %t",
				d.move, d.budget.MovementUsed, d.out, got)
		}
	}
}

func TestIsHostile(t *testing.T) {
	a := testutil.NewMockActor(1).WithGroups(faction.Goblin)
	b := testutil.NewMockActor(2).WithGroups(faction.Adventurer)
	if !IsHostile(a, b) {
		t.Error("expected goblin to be hostile to adventurer")
	}
}

func TestIsHostile_NotHostile(t *testing.T) {
	a := testutil.NewMockActor(1).WithGroups(faction.Adventurer)
	b := testutil.NewMockActor(2).WithGroups(faction.Adventurer)
	if IsHostile(a, b) {
		t.Error("expected adventurer not to be hostile to adventurer")
	}
}

func TestSavingThrowBonus(t *testing.T) {
	data := []struct {
		name      string
		stats     types.Stats
		profs     types.Tags
		profBonus int
		stat      types.Stat
		want      int
	}{
		{"str no prof", types.Stats{Str: 14}, nil, 2, types.Strength, 2},
		{"str with prof", types.Stats{Str: 14}, types.Tags{types.SavingThrowStrength: true}, 2, types.Strength, 4},
		{"dex no prof", types.Stats{Dex: 8}, nil, 2, types.Dexterity, -1},
		{"dex with prof", types.Stats{Dex: 8}, types.Tags{types.SavingThrowDexterity: true}, 2, types.Dexterity, 1},
		{"con with prof", types.Stats{Con: 16}, types.Tags{types.SavingThrowConstitution: true}, 3, types.Constitution, 6},
		{"int no prof", types.Stats{Int: 10}, nil, 2, types.Intelligence, 0},
		{"wis with prof", types.Stats{Wis: 12}, types.Tags{types.SavingThrowWisdom: true}, 2, types.Wisdom, 3},
		{"cha no prof", types.Stats{Cha: 18}, nil, 4, types.Charisma, 4},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			a := actor(d.stats, 30, types.TurnBudget{})
			a.WithProfBonus(d.profBonus).WithProfs(d.profs)
			if got := SavingThrowBonus(a, d.stat); got != d.want {
				t.Errorf("expected %d, got %d", d.want, got)
			}
		})
	}
}

func TestIsProficient(t *testing.T) {
	data := []struct {
		name  string
		prof  types.Tag
		profs types.Tags
		want  bool
	}{
		{"str true", types.SavingThrowStrength, types.Tags{types.SavingThrowStrength: true}, true},
		{"str false", types.SavingThrowStrength, nil, false},
		{"dex true", types.SavingThrowDexterity, types.Tags{types.SavingThrowDexterity: true}, true},
		{"con true", types.SavingThrowConstitution, types.Tags{types.SavingThrowConstitution: true}, true},
		{"int true", types.SavingThrowIntelligence, types.Tags{types.SavingThrowIntelligence: true}, true},
		{"wis true", types.SavingThrowWisdom, types.Tags{types.SavingThrowWisdom: true}, true},
		{"cha true", types.SavingThrowCharisma, types.Tags{types.SavingThrowCharisma: true}, true},
		{"unrelated tag", types.SavingThrowStrength, types.Tags{types.SavingThrowDexterity: true}, false},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			a := actor(types.Stats{}, 30, types.TurnBudget{})
			a.WithProfs(d.profs)
			if got := IsProficient(a, d.prof); got != d.want {
				t.Errorf("expected %t, got %t", d.want, got)
			}
		})
	}
}

func TestAttackBonus(t *testing.T) {
	data := []struct {
		name       string
		stats      types.Stats
		prof       int
		tags       types.Tags
		proficient bool
		want       int
	}{
		// STR=16 → +3, DEX=12 → +1; melee uses STR
		{"melee str", types.Stats{Str: 16, Dex: 12}, 2, types.Tags{types.AttackMelee: true}, false, 3},
		{"melee str proficient", types.Stats{Str: 16, Dex: 12}, 2, types.Tags{types.AttackMelee: true}, true, 5},
		// Finesse picks the higher of STR/DEX
		{"finesse dex wins", types.Stats{Str: 10, Dex: 16}, 2, types.Tags{types.WeaponFinesse: true}, false, 3},
		{"finesse str wins", types.Stats{Str: 16, Dex: 10}, 2, types.Tags{types.WeaponFinesse: true}, false, 3},
		// Ranged always uses DEX; STR=16 (+3), DEX=14 (+2)
		{"ranged uses dex", types.Stats{Str: 16, Dex: 14}, 2, types.Tags{types.AttackRanged: true}, false, 2},
		{"ranged proficient", types.Stats{Str: 16, Dex: 14}, 2, types.Tags{types.AttackRanged: true}, true, 4},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			a := actor(d.stats, 30, types.TurnBudget{})
			a.WithProfBonus(d.prof)
			if got := AttackBonus(a, d.tags, d.proficient); got != d.want {
				t.Errorf("expected %d, got %d", d.want, got)
			}
		})
	}
}

func TestSavingThrowDC(t *testing.T) {
	data := []struct {
		name  string
		stats types.Stats
		prof  int
		stat  types.Stat
		want  int
	}{
		{"str", types.Stats{Str: 14}, 2, types.Strength, 12},     // 8+2+2
		{"wis", types.Stats{Wis: 10}, 3, types.Wisdom, 11},       // 8+3+0
		{"cha", types.Stats{Cha: 8}, 2, types.Charisma, 9},       // 8+2-1
		{"int", types.Stats{Int: 20}, 4, types.Intelligence, 17}, // 8+4+5
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			a := actor(d.stats, 30, types.TurnBudget{})
			a.WithProfBonus(d.prof)
			if got := SavingThrowDC(a, d.stat); got != d.want {
				t.Errorf("expected %d, got %d", d.want, got)
			}
		})
	}
}

func TestIsProficientWithAny(t *testing.T) {
	data := []struct {
		name  string
		profs types.Tags
		tags  types.Tags
		want  bool
	}{
		{
			"match simple",
			types.Tags{types.WeaponCategorySimple: true},
			types.Tags{types.WeaponCategorySimple: true},
			true,
		},
		{
			"no match",
			types.Tags{types.WeaponCategorySimple: true},
			types.Tags{types.WeaponCategoryMartial: true},
			false,
		},
		{
			"multi tag one matches",
			types.Tags{types.WeaponCategoryMartial: true},
			types.Tags{types.WeaponCategorySimple: true, types.WeaponCategoryMartial: true},
			true,
		},
		{"empty profs", nil, types.Tags{types.WeaponCategorySimple: true}, false},
		{"empty tags", types.Tags{types.WeaponCategorySimple: true}, types.Tags{}, false},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			a := actor(types.Stats{}, 30, types.TurnBudget{})
			a.WithProfs(d.profs)
			if got := IsProficientWithAny(a, d.tags); got != d.want {
				t.Errorf("expected %t, got %t", d.want, got)
			}
		})
	}
}

func TestSpellAttackBonus(t *testing.T) {
	data := []struct {
		name  string
		stats types.Stats
		prof  int
		stat  types.Stat
		want  int
	}{
		{"int", types.Stats{Int: 16}, 2, types.Intelligence, 5}, // 3+2
		{"wis", types.Stats{Wis: 14}, 3, types.Wisdom, 5},       // 2+3
		{"cha", types.Stats{Cha: 8}, 2, types.Charisma, 1},      // -1+2
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			a := actor(d.stats, 30, types.TurnBudget{})
			a.WithProfBonus(d.prof)
			if got := SpellAttackBonus(a, d.stat); got != d.want {
				t.Errorf("expected %d, got %d", d.want, got)
			}
		})
	}
}

func TestCanReactOpportunity(t *testing.T) {
	attacker := testutil.NewMockActor(1)
	reactorPos := types.Pos{X: 0, Y: 0}
	adjacentPos := types.Pos{X: 1, Y: 0}
	farPos := types.Pos{X: 5, Y: 0}

	t.Run("moves away from adjacent", func(t *testing.T) {
		reactor := testutil.NewMockActor(2)
		ctx := ReactionCtx{
			Trigger:          types.TriggerAfterMove,
			InitiatorFromPos: adjacentPos,
			InitiatorPos:     farPos,
			ReactorPos:       reactorPos,
		}
		if !CanReact(attacker, reactor, ctx) {
			t.Error("expected opportunity attack when moving away from adjacent position")
		}
	})

	t.Run("was not adjacent", func(t *testing.T) {
		reactor := testutil.NewMockActor(2)
		ctx := ReactionCtx{
			Trigger:          types.TriggerAfterMove,
			InitiatorFromPos: farPos,
			InitiatorPos:     adjacentPos,
			ReactorPos:       reactorPos,
		}
		if CanReact(attacker, reactor, ctx) {
			t.Error("expected no opportunity attack when initiator was not adjacent")
		}
	})

	t.Run("still adjacent after move", func(t *testing.T) {
		reactor := testutil.NewMockActor(2)
		ctx := ReactionCtx{
			Trigger:          types.TriggerAfterMove,
			InitiatorFromPos: types.Pos{X: 1, Y: 0},
			InitiatorPos:     types.Pos{X: 0, Y: 1}, // diagonal — still adjacent8
			ReactorPos:       reactorPos,
		}
		if CanReact(attacker, reactor, ctx) {
			t.Error("expected no opportunity attack when initiator is still adjacent after move")
		}
	})

	t.Run("reactor is disengaged", func(t *testing.T) {
		reactor := testutil.NewMockActor(2)
		if err := reactor.Effs.Add(&types.Effect{Type: types.EffectDisengaged}); err != nil {
			t.Fatalf("setup: %v", err)
		}
		ctx := ReactionCtx{
			Trigger:          types.TriggerAfterMove,
			InitiatorFromPos: adjacentPos,
			InitiatorPos:     farPos,
			ReactorPos:       reactorPos,
		}
		if CanReact(attacker, reactor, ctx) {
			t.Error("expected no opportunity attack when reactor is disengaged")
		}
	})

	t.Run("reaction already used", func(t *testing.T) {
		reactor := testutil.NewMockActor(2).WithTurnBudget(types.TurnBudget{ReactionUsed: true})
		ctx := ReactionCtx{
			Trigger:          types.TriggerAfterMove,
			InitiatorFromPos: adjacentPos,
			InitiatorPos:     farPos,
			ReactorPos:       reactorPos,
		}
		if CanReact(attacker, reactor, ctx) {
			t.Error("expected no opportunity attack when reaction already used")
		}
	})

	t.Run("wrong trigger", func(t *testing.T) {
		reactor := testutil.NewMockActor(2)
		ctx := ReactionCtx{
			Trigger:          types.TriggerAfterAttack,
			InitiatorFromPos: adjacentPos,
			InitiatorPos:     farPos,
			ReactorPos:       reactorPos,
		}
		if CanReact(attacker, reactor, ctx) {
			t.Error("expected no reaction for non-move trigger")
		}
	})
}

func TestCanTarget(t *testing.T) {
	aID := types.ActorID(1)
	tID := types.ActorID(2)

	w := world.New(20, 20)
	w.ActorPos[aID] = types.Pos{X: 0, Y: 0}
	w.ActorPos[tID] = types.Pos{X: 3, Y: 0} // Chebyshev distance = 3

	attacker := testutil.NewMockActor(aID).WithGroups(faction.Adventurer)

	t.Run("dead target no allow dead", func(t *testing.T) {
		target := testutil.NewMockActor(tID).WithGroups(faction.Goblin) // HP=0 → dead
		spec := targeting.TargetSpec{
			Filter:    targeting.FilterHostile,
			AllowDead: false,
			World:     *w,
		}
		ok, reason := CanTarget(attacker, target, spec)
		if ok || reason != "target is dead" {
			t.Errorf("expected false/dead, got ok=%t reason=%q", ok, reason)
		}
	})

	t.Run("dead target allow dead", func(t *testing.T) {
		target := testutil.NewMockActor(tID).WithGroups(faction.Goblin) // HP=0 → dead
		spec := targeting.TargetSpec{
			Filter:      targeting.FilterHostile,
			AllowDead:   true,
			RangeNormal: 5,
			World:       *w,
		}
		ok, _ := CanTarget(attacker, target, spec)
		if !ok {
			t.Error("expected true when AllowDead=true regardless of target HP")
		}
	})

	t.Run("filter blocks neutral relation", func(t *testing.T) {
		target := testutil.NewMockActor(tID).WithGroups(faction.Adventurer)
		target.HP = 10
		spec := targeting.TargetSpec{
			Filter:      targeting.FilterHostile, // neutral relation not allowed
			RangeNormal: 5,
			World:       *w,
		}
		ok, _ := CanTarget(attacker, target, spec)
		if ok {
			t.Error("expected false when filter does not allow the relation")
		}
	})

	t.Run("within range", func(t *testing.T) {
		target := testutil.NewMockActor(tID).WithGroups(faction.Goblin)
		target.HP = 10
		spec := targeting.TargetSpec{
			Filter:      targeting.FilterHostile,
			RangeNormal: 5, // dist=3 ≤ 5
			World:       *w,
		}
		ok, _ := CanTarget(attacker, target, spec)
		if !ok {
			t.Error("expected true when target is within range")
		}
	})

	t.Run("too far", func(t *testing.T) {
		wFar := world.New(20, 20)
		wFar.ActorPos[aID] = types.Pos{X: 0, Y: 0}
		wFar.ActorPos[tID] = types.Pos{X: 7, Y: 0} // dist=7

		target := testutil.NewMockActor(tID).WithGroups(faction.Goblin)
		target.HP = 10
		spec := targeting.TargetSpec{
			Filter:      targeting.FilterHostile,
			RangeNormal: 5, // dist=7 > RangeLong(0) && dist=7 > RangeNormal(5) → too far
			World:       *wFar,
		}
		ok, _ := CanTarget(attacker, target, spec)
		if ok {
			t.Error("expected false when target is beyond range")
		}
	})

	t.Run("requires los clear path", func(t *testing.T) {
		target := testutil.NewMockActor(tID).WithGroups(faction.Goblin)
		target.HP = 10
		spec := targeting.TargetSpec{
			Filter:      targeting.FilterHostile,
			RangeNormal: 5,
			RequiresLOS: true,
			World:       *w, // no walls → clear path
		}
		ok, _ := CanTarget(attacker, target, spec)
		if !ok {
			t.Error("expected true when LOS required and path is clear")
		}
	})

	t.Run("requires los blocked path", func(t *testing.T) {
		wWall := world.New(20, 20)
		wWall.ActorPos[aID] = types.Pos{X: 0, Y: 0}
		wWall.ActorPos[tID] = types.Pos{X: 3, Y: 0}
		wWall.SetWall(types.Pos{X: 1, Y: 0}) // blocks the (0,0)→(3,0) path

		target := testutil.NewMockActor(tID).WithGroups(faction.Goblin)
		target.HP = 10
		spec := targeting.TargetSpec{
			Filter:      targeting.FilterHostile,
			RangeNormal: 5,
			RequiresLOS: true,
			World:       *wWall,
		}
		ok, _ := CanTarget(attacker, target, spec)
		if ok {
			t.Error("expected false when LOS required and path is blocked")
		}
	})
}

func TestMaxSpellSlots(t *testing.T) {
	data := []struct {
		name    string
		classes map[types.ClassKey]types.ClassProgress
		want    [10]int
	}{
		{
			"full caster level 1",
			map[types.ClassKey]types.ClassProgress{testClassFull: {Level: 1}},
			types.SpellSlotTable[1],
		},
		{
			"full caster level 5",
			map[types.ClassKey]types.ClassProgress{testClassFull: {Level: 5}},
			types.SpellSlotTable[5],
		},
		{
			"half caster level 3",
			// effective = (3+1)/2 = 2
			map[types.ClassKey]types.ClassProgress{testClassHalf: {Level: 3}},
			types.SpellSlotTable[2],
		},
		{
			"unknown class key",
			map[types.ClassKey]types.ClassProgress{"class.not.registered": {Level: 5}},
			[10]int{},
		},
		{
			"multiclass full plus half",
			// full(3) + half(2): effective = 3 + (2+1)/2 = 4
			map[types.ClassKey]types.ClassProgress{
				testClassFull: {Level: 3},
				testClassHalf: {Level: 2},
			},
			types.SpellSlotTable[4],
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			c := classer{classes: d.classes}
			if got := MaxSpellSlots(c); got != d.want {
				t.Errorf("expected %v, got %v", d.want, got)
			}
		})
	}
}

func TestAC_PrecomputedAC(t *testing.T) {
	a := actor(types.Stats{Dex: 10}, 30, types.TurnBudget{})
	if got := AC(a, ArmorClassCtx{AC: 18}); got != 18 {
		t.Errorf("precomputed AC: expected 18, got %d", got)
	}
}

func TestAC_CustomBase(t *testing.T) {
	a := actor(types.Stats{Dex: 10}, 30, types.TurnBudget{})
	if got := AC(a, ArmorClassCtx{Base: 12}); got != 12 {
		t.Errorf("custom base: expected 12, got %d", got)
	}
}

func TestAC_WithArmor(t *testing.T) {
	a := actor(types.Stats{Dex: 10}, 30, types.TurnBudget{})
	a.WithArmor(&testutil.StubArmorItem{ItemAC: 16})
	if got := AC(a, ArmorClassCtx{}); got != 16 {
		t.Errorf("armor AC: expected 16, got %d", got)
	}
}

func TestMaxActions_WithActionSurging(t *testing.T) {
	a := actor(types.Stats{}, 30, types.TurnBudget{})
	if err := a.Effs.Add(&types.Effect{Type: types.EffectActionSurging}); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if got := MaxActions(a); got != 2 {
		t.Errorf("action surging: expected 2, got %d", got)
	}
}

func TestMaxAttacks_WithActionSurging(t *testing.T) {
	a := actor(types.Stats{}, 30, types.TurnBudget{})
	if err := a.Effs.Add(&types.Effect{Type: types.EffectActionSurging}); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if got := MaxAttacks(a); got != 2 {
		t.Errorf("action surging: expected 2, got %d", got)
	}
}

func TestHasAction_BlockingEffect(t *testing.T) {
	a := actor(types.Stats{}, 30, types.TurnBudget{})
	if err := a.Effs.Add(&types.Effect{Type: types.EffectIncapacitated}); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if HasAction(a) {
		t.Error("expected HasAction=false with incapacitated effect")
	}
}

func TestHasAttack_BlockingEffect(t *testing.T) {
	a := actor(types.Stats{}, 30, types.TurnBudget{})
	if err := a.Effs.Add(&types.Effect{Type: types.EffectIncapacitated}); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if HasAttack(a) {
		t.Error("expected HasAttack=false with incapacitated effect")
	}
}

func TestRelationBetween_Self(t *testing.T) {
	a := testutil.NewMockActor(1).WithGroups(faction.Adventurer)
	rel := RelationBetween(a, a)
	if rel != targeting.RelationSelf {
		t.Errorf("expected RelationSelf, got %v", rel)
	}
}

func TestRelationBetween_TargetHostileToSource(t *testing.T) {
	source := testutil.NewMockActor(1).WithGroups(faction.Adventurer)
	target := testutil.NewMockActor(2).WithGroups(faction.Undead)
	rel := RelationBetween(source, target)
	if rel != targeting.RelationHostile {
		t.Errorf("expected RelationHostile when target is hostile to source, got %v", rel)
	}
}

func TestCanReact_MoveAwayWithSink(t *testing.T) {
	attacker := testutil.NewMockActor(1)
	reactor := testutil.NewMockActor(2)
	sink := trace.NewCaptureSink()
	ctx := ReactionCtx{
		Trigger:          types.TriggerAfterMove,
		InitiatorFromPos: types.Pos{X: 1, Y: 0},
		InitiatorPos:     types.Pos{X: 5, Y: 0},
		ReactorPos:       types.Pos{X: 0, Y: 0},
		Sink:             sink,
	}
	if !CanReact(attacker, reactor, ctx) {
		t.Error("expected opportunity attack when moving away")
	}
	if sink.Count() == 0 {
		t.Error("expected sink to receive a move-away event")
	}
}

func TestCanReact_DisengagedWithSink(t *testing.T) {
	attacker := testutil.NewMockActor(1)
	reactor := testutil.NewMockActor(2)
	if err := reactor.Effs.Add(&types.Effect{Type: types.EffectDisengaged}); err != nil {
		t.Fatalf("setup: %v", err)
	}
	sink := trace.NewCaptureSink()
	ctx := ReactionCtx{
		Trigger:          types.TriggerAfterMove,
		InitiatorFromPos: types.Pos{X: 1, Y: 0},
		InitiatorPos:     types.Pos{X: 5, Y: 0},
		ReactorPos:       types.Pos{X: 0, Y: 0},
		Sink:             sink,
	}
	if CanReact(attacker, reactor, ctx) {
		t.Error("expected no opportunity attack when disengaged")
	}
	if sink.Count() == 0 {
		t.Error("expected sink to receive a disengaged event")
	}
}

func TestCanTarget_AttackerNotInWorld(t *testing.T) {
	aID := types.ActorID(10)
	tID := types.ActorID(11)
	w := world.New(20, 20)
	w.ActorPos[tID] = types.Pos{X: 3, Y: 0}

	attacker := testutil.NewMockActor(aID).WithGroups(faction.Adventurer)
	target := testutil.NewMockActor(tID).WithGroups(faction.Goblin)
	target.HP = 10

	spec := targeting.TargetSpec{
		Filter:      targeting.FilterHostile,
		RangeNormal: 5,
		RequiresLOS: true,
		World:       *w,
	}
	ok, reason := CanTarget(attacker, target, spec)
	if ok || reason != "don't know where attacker is in world" {
		t.Errorf("expected false/attacker not in world, got ok=%t reason=%q", ok, reason)
	}
}

func TestCanTarget_TargetNotInWorld(t *testing.T) {
	aID := types.ActorID(12)
	tID := types.ActorID(13)
	w := world.New(20, 20)
	w.ActorPos[aID] = types.Pos{X: 0, Y: 0}

	attacker := testutil.NewMockActor(aID).WithGroups(faction.Adventurer)
	target := testutil.NewMockActor(tID).WithGroups(faction.Goblin)
	target.HP = 10

	spec := targeting.TargetSpec{
		Filter:      targeting.FilterHostile,
		RangeNormal: 5,
		RequiresLOS: true,
		World:       *w,
	}
	ok, reason := CanTarget(attacker, target, spec)
	if ok || reason != "don't know where target is in world" {
		t.Errorf("expected false/target not in world, got ok=%t reason=%q", ok, reason)
	}
}

func TestCanCast(t *testing.T) {
	slots := [10]int{0, 2} // 2 level-1 slots, rest empty

	data := []struct {
		name      string
		budget    types.TurnBudget
		slots     [10]int
		castLevel int
		spellKey  types.SpellKey
		want      bool
	}{
		{"unknown spell", types.TurnBudget{}, slots, 1, "test.rules.not.registered", false},
		{"no slots remaining", types.TurnBudget{}, [10]int{}, 1, testSpellAction, false},
		{"action spell available", types.TurnBudget{}, slots, 1, testSpellAction, true},
		{"action spell action used", types.TurnBudget{ActionsUsed: 1}, slots, 1, testSpellAction, false},
		{"bonus spell available", types.TurnBudget{}, slots, 1, testSpellBonus, true},
		{"bonus spell bonus used", types.TurnBudget{BonusActionUsed: true}, slots, 1, testSpellBonus, false},
		{"reaction spell available", types.TurnBudget{}, slots, 1, testSpellReact, true},
		{"reaction spell reaction used", types.TurnBudget{ReactionUsed: true}, slots, 1, testSpellReact, false},
		{"no-cost spell available", types.TurnBudget{}, slots, 1, testSpellNoCost, true},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			a := actor(types.Stats{}, 30, d.budget)
			a.WithSpellSlots(d.slots)
			if got := CanCast(a, d.castLevel, d.spellKey); got != d.want {
				t.Errorf("expected %t, got %t", d.want, got)
			}
		})
	}
}

func TestCanPay(t *testing.T) {
	spent := types.TurnBudget{ActionsUsed: 1, AttacksUsed: 1, BonusActionUsed: true, ReactionUsed: true}
	cases := []struct {
		name   string
		cost   types.ActionCost
		budget types.TurnBudget
		want   bool
	}{
		{"action available", types.CostAction, types.TurnBudget{}, true},
		{"action spent", types.CostAction, spent, false},
		{"bonus action available", types.CostBonusAction, types.TurnBudget{}, true},
		{"bonus action spent", types.CostBonusAction, spent, false},
		{"reaction available", types.CostReaction, types.TurnBudget{}, true},
		{"reaction spent", types.CostReaction, spent, false},
		{"attack available", types.CostAttack, types.TurnBudget{}, true},
		{"attack spent", types.CostAttack, spent, false},
		{"free", types.CostFree, spent, true},
		{"unset", 0, spent, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CanPay(actor(types.Stats{}, 30, tc.budget), tc.cost); got != tc.want {
				t.Errorf("CanPay(%v) = %v, want %v", tc.cost, got, tc.want)
			}
		})
	}
}
