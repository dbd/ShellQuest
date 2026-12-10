package rules

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/area"
	"github.com/dbd/ShellQuest/internal/domain/faction"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	specsclass "github.com/dbd/ShellQuest/internal/domain/specs/class"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
	_ "github.com/dbd/ShellQuest/internal/testutil/fixtures"
)

const (
	testClassFull types.ClassKey = "test.rules.fullcaster"
	testClassHalf types.ClassKey = "test.rules.halfcaster"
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
}

// classer is a local stub for the Classer interface used in MaxSpellSlots tests.
type classer struct {
	classes map[types.ClassKey]types.ClassProgress
}

func (c classer) Classes() map[types.ClassKey]types.ClassProgress { return c.classes }

func actor(stats types.Stats, move types.DistanceFeet, budget types.TurnBudget) *testutil.Actor {
	a := testutil.NewMockActor(0)
	a.WithStats(stats).WithMovement(move).WithTurnBudget(budget)
	a.HP = 10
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

func TestCanAct(t *testing.T) {
	data := []struct {
		budget types.TurnBudget
		out    bool
	}{
		{types.TurnBudget{}, true},
		{types.TurnBudget{ActionsUsed: []types.ActionType{types.ActionAttack}}, false},
	}
	for _, d := range data {
		a := actor(types.Stats{}, 30, d.budget)
		if got := HasAction(a); got != d.out {
			t.Errorf("CanAct(actionsUsed=%v): expected %t, got %t", d.budget.ActionsUsed, d.out, got)
		}
	}
}

func TestCanAttack(t *testing.T) {
	data := []struct {
		budget types.TurnBudget
		out    bool
	}{
		{types.TurnBudget{}, true},
		{types.TurnBudget{ActionsUsed: []types.ActionType{types.ActionAttack}}, false},
	}
	for _, d := range data {
		a := actor(types.Stats{}, 30, d.budget)
		if got := HasAttack(a); got != d.out {
			t.Errorf("CanAttack(actionsUsed=%v): expected %t, got %t", d.budget.ActionsUsed, d.out, got)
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

func TestHasReaction(t *testing.T) {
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
			t.Errorf("HasReaction(used=%v): expected %t, got %t", d.budget.ReactionUsed, d.out, got)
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

func TestCanTarget(t *testing.T) {
	aID := types.ActorID(1)
	tID := types.ActorID(2)

	w := area.New(20, 20)
	w.ActorPos[aID] = types.Pos{X: 0, Y: 0}
	w.ActorPos[tID] = types.Pos{X: 3, Y: 0} // Chebyshev distance = 3

	attacker := testutil.NewMockActor(aID).WithGroups(faction.Adventurer)

	t.Run("dead target no allow dead", func(t *testing.T) {
		target := testutil.NewMockActor(tID).WithGroups(faction.Goblin) // HP=0 → dead
		spec := targeting.TargetSpec{
			Filter:    targeting.FilterHostile,
			AllowDead: false,
			Area:      *w,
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
			Area:        *w,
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
			Area:        *w,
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
			Area:        *w,
		}
		ok, _ := CanTarget(attacker, target, spec)
		if !ok {
			t.Error("expected true when target is within range")
		}
	})

	t.Run("too far", func(t *testing.T) {
		wFar := area.New(20, 20)
		wFar.ActorPos[aID] = types.Pos{X: 0, Y: 0}
		wFar.ActorPos[tID] = types.Pos{X: 7, Y: 0} // dist=7

		target := testutil.NewMockActor(tID).WithGroups(faction.Goblin)
		target.HP = 10
		spec := targeting.TargetSpec{
			Filter:      targeting.FilterHostile,
			RangeNormal: 5, // dist=7 > RangeLong(0) && dist=7 > RangeNormal(5) → too far
			Area:        *wFar,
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
			Area:        *w, // no walls → clear path
		}
		ok, _ := CanTarget(attacker, target, spec)
		if !ok {
			t.Error("expected true when LOS required and path is clear")
		}
	})

	t.Run("requires los blocked path", func(t *testing.T) {
		wWall := area.New(20, 20)
		wWall.ActorPos[aID] = types.Pos{X: 0, Y: 0}
		wWall.ActorPos[tID] = types.Pos{X: 3, Y: 0}
		wWall.SetWall(types.Pos{X: 1, Y: 0}) // blocks the (0,0)→(3,0) path

		target := testutil.NewMockActor(tID).WithGroups(faction.Goblin)
		target.HP = 10
		spec := targeting.TargetSpec{
			Filter:      targeting.FilterHostile,
			RangeNormal: 5,
			RequiresLOS: true,
			Area:        *wWall,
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

// TestAC_BonusAfterOverride: a bonus such as Shield's is added to an override
// such as Unarmored Defense's, and to the base.
func TestAC_BonusAfterOverride(t *testing.T) {
	a := actor(types.Stats{Dex: 10}, 30, types.TurnBudget{})
	if got := AC(a, ArmorClassCtx{AC: 14, Bonus: 5}); got != 19 {
		t.Errorf("override with bonus: expected 19, got %d", got)
	}
	if got := AC(a, ArmorClassCtx{Bonus: 5}); got != 15 {
		t.Errorf("base with bonus: expected 15, got %d", got)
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

func TestCanTarget_AttackerNotInArea(t *testing.T) {
	aID := types.ActorID(10)
	tID := types.ActorID(11)
	w := area.New(20, 20)
	w.ActorPos[tID] = types.Pos{X: 3, Y: 0}

	attacker := testutil.NewMockActor(aID).WithGroups(faction.Adventurer)
	target := testutil.NewMockActor(tID).WithGroups(faction.Goblin)
	target.HP = 10

	spec := targeting.TargetSpec{
		Filter:      targeting.FilterHostile,
		RangeNormal: 5,
		RequiresLOS: true,
		Area:        *w,
	}
	ok, reason := CanTarget(attacker, target, spec)
	if ok || reason != "don't know where attacker is in area" {
		t.Errorf("expected false/attacker not in area, got ok=%t reason=%q", ok, reason)
	}
}

func TestCanTarget_TargetNotInArea(t *testing.T) {
	aID := types.ActorID(12)
	tID := types.ActorID(13)
	w := area.New(20, 20)
	w.ActorPos[aID] = types.Pos{X: 0, Y: 0}

	attacker := testutil.NewMockActor(aID).WithGroups(faction.Adventurer)
	target := testutil.NewMockActor(tID).WithGroups(faction.Goblin)
	target.HP = 10

	spec := targeting.TargetSpec{
		Filter:      targeting.FilterHostile,
		RangeNormal: 5,
		RequiresLOS: true,
		Area:        *w,
	}
	ok, reason := CanTarget(attacker, target, spec)
	if ok || reason != "don't know where target is in area" {
		t.Errorf("expected false/target not in area, got ok=%t reason=%q", ok, reason)
	}
}

func TestCanPay(t *testing.T) {
	spent := types.TurnBudget{ActionsUsed: []types.ActionType{types.ActionAttack}, BonusActionUsed: true, ReactionUsed: true}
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

// TestPayError_Dead: an actor at 0 hit points can't pay for an action, bonus
// action or reaction, but movement and free costs are unaffected.
func TestPayError_Dead(t *testing.T) {
	dead := actor(types.Stats{}, 30, types.TurnBudget{})
	dead.HP = 0
	for _, cost := range []types.ActionCost{types.CostAction, types.CostBonusAction, types.CostReaction} {
		if err := PayError(dead, cost); err == nil || err.Error() != "can't act at 0 hit points" {
			t.Errorf("cost %v: want refused at 0 hit points, got %v", cost, err)
		}
	}
	for _, cost := range []types.ActionCost{types.CostMovement, types.CostFree} {
		if err := PayError(dead, cost); err != nil {
			t.Errorf("cost %v: want allowed, got %v", cost, err)
		}
	}
}

// actionCoverStub covers one action at a cost, and records the budget it was
// asked with.
type actionCoverStub struct {
	testutil.StubFeature
	covers types.ActionType
	cost   types.ActionCost
	saw    types.TurnBudget
}

func newActionCover(covers types.ActionType, cost types.ActionCost) *actionCoverStub {
	return &actionCoverStub{StubFeature: testutil.StubFeature{FeatureID: types.NewFeatureInstanceID()}, covers: covers, cost: cost}
}

func (s *actionCoverStub) Use(*hooks.UseCtx)      {}
func (s *actionCoverStub) Cost() types.ActionCost { return s.cost }
func (s *actionCoverStub) ModifyActionUsage(ctx *hooks.TurnCtx, a types.ActionType) bool {
	s.saw = ctx.Budget
	return a == s.covers
}

// movementCoverStub covers the next tile when covers is set.
type movementCoverStub struct {
	testutil.StubFeature
	covers bool
}

func newMovementCover(covers bool) *movementCoverStub {
	return &movementCoverStub{StubFeature: testutil.StubFeature{FeatureID: types.NewFeatureInstanceID()}, covers: covers}
}

func (s *movementCoverStub) Use(*hooks.UseCtx)                       {}
func (s *movementCoverStub) ModifyMovementUsage(*hooks.TurnCtx) bool { return s.covers }

// TestActionCover: the first free cover for the action is returned, asked
// with the actor's budget. A cover for another action, or one with a cost, is
// not.
func TestActionCover(t *testing.T) {
	spent := types.TurnBudget{ActionsUsed: []types.ActionType{types.ActionAttack}}
	if _, ok := ActionCover(actor(types.Stats{}, 30, spent), types.ActionAttack); ok {
		t.Error("no features: want no cover")
	}

	costly := newActionCover(types.ActionAttack, types.CostBonusAction)
	free := newActionCover(types.ActionAttack, types.CostFree)
	second := newActionCover(types.ActionAttack, types.CostFree)
	a := actor(types.Stats{}, 30, spent).WithFeature(costly).WithFeature(free).WithFeature(second)

	got, ok := ActionCover(a, types.ActionAttack)
	if !ok || got != hooks.ModifyActionUsage(free) {
		t.Errorf("want the first free cover, got %v, %t", got, ok)
	}
	if len(free.saw.ActionsUsed) != 1 {
		t.Errorf("want the cover asked with the actor's budget, got %+v", free.saw)
	}
	if _, ok := ActionCover(a, types.ActionCast); ok {
		t.Error("want no cover for an action no feature covers")
	}
}

// TestHasAttack_Cover: with the action spent, a free cover still allows an
// attack; a cover with a cost does not, and nothing does under an
// action-blocking effect.
func TestHasAttack_Cover(t *testing.T) {
	spent := types.TurnBudget{ActionsUsed: []types.ActionType{types.ActionAttack}}
	if !HasAttack(actor(types.Stats{}, 30, spent).WithFeature(newActionCover(types.ActionAttack, types.CostFree))) {
		t.Error("free cover: want an attack")
	}
	if HasAttack(actor(types.Stats{}, 30, spent).WithFeature(newActionCover(types.ActionAttack, types.CostBonusAction))) {
		t.Error("cover with a cost: want no attack")
	}
	blocked := actor(types.Stats{}, 30, types.TurnBudget{}).WithFeature(newActionCover(types.ActionAttack, types.CostFree))
	if err := blocked.Effs.Add(&types.Effect{Type: types.EffectIncapacitated}); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if HasAttack(blocked) {
		t.Error("incapacitated: want no attack, even with a cover")
	}
}

// TestHasMovement_Cover: with base movement spent, a cover that covers the
// next tile allows a move; one that doesn't, or a movement-blocking effect,
// does not.
func TestHasMovement_Cover(t *testing.T) {
	spent := types.TurnBudget{MovementUsed: 6}
	if !HasMovement(actor(types.Stats{}, 30, spent).WithFeature(newMovementCover(true))) {
		t.Error("covering feature: want movement")
	}
	if HasMovement(actor(types.Stats{}, 30, spent).WithFeature(newMovementCover(false))) {
		t.Error("feature not covering: want no movement")
	}
	if _, ok := MovementCover(actor(types.Stats{}, 30, spent)); ok {
		t.Error("no features: want no cover")
	}
	grappled := actor(types.Stats{}, 30, types.TurnBudget{}).WithFeature(newMovementCover(true))
	if err := grappled.Effs.Add(&types.Effect{Type: types.EffectGrappled}); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if HasMovement(grappled) {
		t.Error("grappled: want no movement, even with a cover")
	}
}
