package types_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

// --- distance ---

func TestTileToFeet(t *testing.T) {
	data := []struct {
		in  types.DistanceTiles
		out types.DistanceFeet
	}{
		{0, 0},
		{1, 5},
		{6, 30},
	}
	for _, d := range data {
		if got := types.TileToFeet(d.in); got != d.out {
			t.Errorf("TileToFeet(%d): expected %d, got %d", d.in, d.out, got)
		}
	}
}

func TestFeetToTiles(t *testing.T) {
	data := []struct {
		in  types.DistanceFeet
		out types.DistanceTiles
	}{
		{0, 0},
		{5, 1},
		{30, 6},
	}
	for _, d := range data {
		if got := types.FeetToTiles(d.in); got != d.out {
			t.Errorf("FeetToTiles(%d): expected %d, got %d", d.in, d.out, got)
		}
	}
}

func TestDistanceFeet_Tiles(t *testing.T) {
	if got := types.DistanceFeet(30).Tiles(); got != 6 {
		t.Errorf("expected 6, got %d", got)
	}
}

func TestDistanceTiles_Feet(t *testing.T) {
	if got := types.DistanceTiles(6).Feet(); got != 30 {
		t.Errorf("expected 30, got %d", got)
	}
}

func TestToFeet(t *testing.T) {
	data := []struct {
		in  any
		out types.DistanceFeet
	}{
		{types.DistanceFeet(10), 10},
		{types.DistanceTiles(2), 10},
		{"unknown", 999}, // unknown type returns sentinel
	}
	for _, d := range data {
		if got := types.ToFeet(d.in); got != d.out {
			t.Errorf("ToFeet(%v): expected %d, got %d", d.in, d.out, got)
		}
	}
}

func TestToTiles(t *testing.T) {
	data := []struct {
		in  any
		out types.DistanceTiles
	}{
		{types.DistanceTiles(3), 3},
		{types.DistanceFeet(15), 3},
		{"unknown", 999},
	}
	for _, d := range data {
		if got := types.ToTiles(d.in); got != d.out {
			t.Errorf("ToTiles(%v): expected %d, got %d", d.in, d.out, got)
		}
	}
}

// --- duration ---

func TestDuration_String(t *testing.T) {
	data := []struct {
		in  types.Duration
		out string
	}{
		{types.DurationInstaneous, "Instaneous"},
		{types.DurationOneMinute, "1 Minute"},
		{types.DurationTenMinute, "10 Minutes"},
		{types.DurationOneHour, "1 Hour"},
		{types.DurationTwentyFourHour, "24 Hours"},
		{types.DurationIndefinite, "Unknown"}, // hits default
	}
	for _, d := range data {
		if got := d.in.String(); got != d.out {
			t.Errorf("Duration(%d).String(): expected %q, got %q", d.in, d.out, got)
		}
	}
}

func TestDuration_Ticks(t *testing.T) {
	data := []struct {
		in  types.Duration
		out types.Tick
	}{
		{types.DurationInstaneous, 0},
		{types.DurationOneMinute, 10},
		{types.DurationTenMinute, 100},
		{types.DurationOneHour, 600},
		{types.DurationTwentyFourHour, 14400},
		{types.DurationIndefinite, 0}, // hits default
	}
	for _, d := range data {
		if got := d.in.Ticks(); got != d.out {
			t.Errorf("Duration(%d).Ticks(): expected %d, got %d", d.in, d.out, got)
		}
	}
}

// --- stats ---

func TestStat_String(t *testing.T) {
	data := []struct {
		in  types.Stat
		out string
	}{
		{types.Strength, "Strength"},
		{types.Dexterity, "Dexterity"},
		{types.Constitution, "Constitution"},
		{types.Intelligence, "Intelligence"},
		{types.Wisdom, "Wisdom"},
		{types.Charisma, "Charisma"},
		{types.Stat(99), "Unknown"},
	}
	for _, d := range data {
		if got := d.in.String(); got != d.out {
			t.Errorf("Stat(%d).String(): expected %q, got %q", d.in, d.out, got)
		}
	}
}

func TestStat_Abbr(t *testing.T) {
	data := []struct {
		in  types.Stat
		out string
	}{
		{types.Strength, "STR"},
		{types.Dexterity, "DEX"},
		{types.Constitution, "CON"},
		{types.Intelligence, "INT"},
		{types.Wisdom, "WIS"},
		{types.Charisma, "CHA"},
		{types.Stat(99), "???"},
	}
	for _, d := range data {
		if got := d.in.Abbr(); got != d.out {
			t.Errorf("Stat(%d).Abbr(): expected %q, got %q", d.in, d.out, got)
		}
	}
}

func TestStats_Get(t *testing.T) {
	s := types.Stats{Str: 16, Dex: 14, Con: 12, Int: 10, Wis: 8, Cha: 6}
	data := []struct {
		stat types.Stat
		out  int
	}{
		{types.Strength, 16},
		{types.Dexterity, 14},
		{types.Constitution, 12},
		{types.Intelligence, 10},
		{types.Wisdom, 8},
		{types.Charisma, 6},
		{types.Stat(99), 10}, // default
	}
	for _, d := range data {
		if got := s.Get(d.stat); got != d.out {
			t.Errorf("Stats.Get(%s): expected %d, got %d", d.stat, d.out, got)
		}
	}
}

func TestStats_Modifier(t *testing.T) {
	// Test stats >= 10 (no adjustment)
	s := types.Stats{Str: 20, Dex: 14, Con: 10, Int: 8, Wis: 12, Cha: 1}
	data := []struct {
		stat types.Stat
		out  int
	}{
		{types.Strength, 5},      // (20-10)/2
		{types.Dexterity, 2},     // (14-10)/2
		{types.Constitution, 0},  // (10-10)/2
		{types.Intelligence, -1}, // 8 < 10 → 8-1=7; (7-10)/2 = -1
		{types.Wisdom, 1},        // (12-10)/2
		{types.Charisma, -5},     // 1 < 10 → 1-1=0; (0-10)/2 = -5
		{types.Stat(99), 0},      // default
	}
	for _, d := range data {
		if got := s.Modifier(d.stat); got != d.out {
			t.Errorf("Stats.Modifier(%s): expected %d, got %d", d.stat, d.out, got)
		}
	}

	// Test each stat < 10 to cover the adjustment branch
	below10 := types.Stats{Str: 8, Dex: 8, Con: 8, Int: 14, Wis: 8, Cha: 14}
	belowCases := []struct {
		stat types.Stat
		out  int
	}{
		{types.Strength, -1},     // 8 < 10 → 7; (7-10)/2 = -1
		{types.Dexterity, -1},    // 8 < 10 → 7; (7-10)/2 = -1
		{types.Constitution, -1}, // 8 < 10 → 7; (7-10)/2 = -1
		{types.Wisdom, -1},       // 8 < 10 → 7; (7-10)/2 = -1
	}
	for _, d := range belowCases {
		if got := below10.Modifier(d.stat); got != d.out {
			t.Errorf("Stats.Modifier(%s) <10: expected %d, got %d", d.stat, d.out, got)
		}
	}
}

// --- tags ---

type testTag string

func (t testTag) String() string { return string(t) }

func TestTags_HasAddRemove(t *testing.T) {
	tags := make(types.Tags)
	tag := testTag("fire")

	if tags.Has(tag) {
		t.Error("expected false before add")
	}
	tags.Add(tag)
	if !tags.Has(tag) {
		t.Error("expected true after add")
	}
	tags.Remove(tag)
	if tags.Has(tag) {
		t.Error("expected false after remove")
	}
}

func TestDamageType_String(t *testing.T) {
	if got := types.DamageSlashing.String(); got != "slashing" {
		t.Errorf("expected %q, got %q", "slashing", got)
	}
}

func TestWeaponSkill_String(t *testing.T) {
	if got := types.WeaponFinesse.String(); got != "finesse" {
		t.Errorf("expected %q, got %q", "finesse", got)
	}
}

func TestAttackType_String(t *testing.T) {
	if got := types.AttackMelee.String(); got != "melee" {
		t.Errorf("expected %q, got %q", "melee", got)
	}
}

// --- pos ---

func TestPos_Add(t *testing.T) {
	p := types.Pos{X: 1, Y: 2}
	got := p.Add(types.Pos{X: 3, Y: 4})
	if got.X != 4 || got.Y != 6 {
		t.Errorf("expected {4,6}, got %v", got)
	}
}

func TestPos_AddXY(t *testing.T) {
	p := types.Pos{X: 1, Y: 2}
	got := p.AddXY(3, 4)
	if got.X != 4 || got.Y != 6 {
		t.Errorf("expected {4,6}, got %v", got)
	}
}

func TestPos_Adjacent8(t *testing.T) {
	p := types.Pos{X: 5, Y: 5}
	adj := p.Adjacent8()
	if len(adj) != 8 {
		t.Errorf("expected 8 adjacent positions, got %d", len(adj))
	}
}

func TestPos_Adjacent4(t *testing.T) {
	p := types.Pos{X: 5, Y: 5}
	adj := p.Adjacent4()
	if len(adj) != 4 {
		t.Errorf("expected 4 adjacent positions, got %d", len(adj))
	}
}

func TestPos_Equals(t *testing.T) {
	data := []struct {
		a, b types.Pos
		out  bool
	}{
		{types.Pos{1, 2}, types.Pos{1, 2}, true},
		{types.Pos{1, 2}, types.Pos{1, 3}, false},
	}
	for _, d := range data {
		if got := d.a.Equals(d.b); got != d.out {
			t.Errorf("Equals(%v, %v): expected %t, got %t", d.a, d.b, d.out, got)
		}
	}
}

func TestPos_IsAdjacent8(t *testing.T) {
	p := types.Pos{X: 5, Y: 5}
	data := []struct {
		q   types.Pos
		out bool
	}{
		{types.Pos{6, 5}, true},  // east
		{types.Pos{6, 6}, true},  // diagonal
		{types.Pos{5, 5}, false}, // self
		{types.Pos{7, 5}, false}, // two away
	}
	for _, d := range data {
		if got := p.IsAdjacent8(d.q); got != d.out {
			t.Errorf("IsAdjacent8(%v): expected %t, got %t", d.q, d.out, got)
		}
	}
}

// --- id ---

func TestNewIDs_Unique(t *testing.T) {
	a1 := types.NewActorID()
	a2 := types.NewActorID()
	if a1 == a2 {
		t.Error("NewActorID: expected unique IDs")
	}

	f1 := types.NewFeatureInstanceID()
	f2 := types.NewFeatureInstanceID()
	if f1 == f2 {
		t.Error("NewFeatureInstanceID: expected unique IDs")
	}

	c1 := types.NewClassInstanceID()
	c2 := types.NewClassInstanceID()
	if c1 == c2 {
		t.Error("NewClassInstanceID: expected unique IDs")
	}

	s1 := types.NewSpellID()
	s2 := types.NewSpellID()
	if s1 == s2 {
		t.Error("NewSpellID: expected unique IDs")
	}

	i1 := types.NewItemInstanceID()
	i2 := types.NewItemInstanceID()
	if i1 == i2 {
		t.Error("NewItemInstanceID: expected unique IDs")
	}
}

// --- action ---

func TestActionType_String(t *testing.T) {
	data := []struct {
		in  types.ActionType
		out string
	}{
		{types.ActionAttack, "Attack"},
		{types.ActionCast, "Cast"},
		{types.ActionUseItem, "UseItem"},
		{types.ActionDash, "Dash"},
		{types.ActionDisengage, "Disengage"},
		{types.ActionDodge, "Dodge"},
		{types.ActionHelp, "Help"},
		{types.ActionHide, "Hide"},
		{types.ActionReady, "Ready"},
		{types.ActionSearch, "Search"},
		{types.ActionMove, "Move"},
		{types.ActionActivate, "Activate"},
		{types.ActionType(99), "Unknown"},
	}
	for _, d := range data {
		if got := d.in.String(); got != d.out {
			t.Errorf("ActionType(%d).String(): expected %q, got %q", d.in, d.out, got)
		}
	}
}

// --- class_key ---

func TestClassKeyFromString(t *testing.T) {
	data := []struct {
		in  string
		out types.ClassKey
	}{
		{"class.barbarian", types.ClassBarbarian},
		{"class.bard", types.ClassBard},
		{"class.cleric", types.ClassCleric},
		{"class.druid", types.ClassDruid},
		{"class.fighter", types.ClassFighter},
		{"class.monk", types.ClassMonk},
		{"class.paladin", types.ClassPaladin},
		{"class.ranger", types.ClassRanger},
		{"class.rogue", types.ClassRogue},
		{"class.sorcerer", types.ClassSorcerer},
		{"class.warlock", types.ClassWarlock},
		{"class.wizard", types.ClassWizard},
		{"class.unknown", types.ClassUnknown},
		{"nope", types.ClassUnknown},
	}
	for _, d := range data {
		if got := types.ClassKeyFromString(d.in); got != d.out {
			t.Errorf("ClassKeyFromString(%q): expected %q, got %q", d.in, d.out, got)
		}
	}
}

// --- items ---

func TestItemCategory_String(t *testing.T) {
	data := []struct {
		in  types.ItemCategory
		out string
	}{
		{types.ItemWeapon, "Weapon"},
		{types.ItemArmor, "Armor"},
		{types.ItemScroll, "Scroll"},
		{types.ItemTool, "Tool"},
		{types.ItemContainer, "Container"},
		{types.ItemPotion, "Potion"},
		{types.ItemAmmo, "Ammo"},
		{types.ItemConsumable, "Consumable"},
		{types.ItemItem, "Item"},
		{types.ItemCategory(99), "Unknown"},
	}
	for _, d := range data {
		if got := d.in.String(); got != d.out {
			t.Errorf("ItemCategory(%d).String(): expected %q, got %q", d.in, d.out, got)
		}
	}
}

func TestWeaponCategory_String(t *testing.T) {
	data := []struct {
		in  types.WeaponCategory
		out string
	}{
		{types.WeaponCategorySimple, "Simple"},
		{types.WeaponCategoryMartial, "Martial"},
		{types.WeaponCategory(99), "Unknown"},
	}
	for _, d := range data {
		if got := d.in.String(); got != d.out {
			t.Errorf("WeaponCategory(%d).String(): expected %q, got %q", d.in, d.out, got)
		}
	}
}

// stubItem satisfies the types.Item interface for Inventory tests.
type stubItem struct {
	id       types.ItemInstanceID
	name     string
	category types.ItemCategory
}

func (s *stubItem) ID() types.ItemInstanceID { return s.id }
func (s *stubItem) Name() string             { return s.name }
func (s *stubItem) Type() types.ItemCategory { return s.category }
func (s *stubItem) Rarity() types.Rarity     { return types.RarityCommon }
func (s *stubItem) Weight() int              { return 1 }

func TestInventory_GetItem(t *testing.T) {
	a := &stubItem{id: 10, name: "sword"}
	b := &stubItem{id: 20, name: "shield"}
	var ia types.Item = a
	var ib types.Item = b
	inv := types.Inventory{&ia, &ib}

	if got := inv.GetItem(10); got == nil || got.Name() != "sword" {
		t.Errorf("GetItem(10): expected sword, got %v", got)
	}
	if got := inv.GetItem(99); got != nil {
		t.Errorf("GetItem(99): expected nil, got %v", got)
	}
}

// --- effect ---

func TestEffect_Tick_Normal(t *testing.T) {
	e := types.Effect{Type: types.EffectBlinded, Ticks: 2}
	if e.Tick() {
		t.Error("expected false on first tick (Ticks→1)")
	}
	if !e.Tick() {
		t.Error("expected true on second tick (Ticks→0)")
	}
}

func TestEffect_Tick_Expires(t *testing.T) {
	e := types.Effect{Type: types.EffectBlinded, Ticks: 1}
	if !e.Tick() {
		t.Error("expected true when ticks reach 0")
	}
}

func TestEffect_Tick_Indefinite(t *testing.T) {
	e := types.Effect{Type: types.EffectBlinded, Duration: types.DurationIndefinite, Ticks: 1}
	if e.Tick() {
		t.Error("expected false for indefinite duration")
	}
}

// --- spells ---

func TestSpellSourceKey_String(t *testing.T) {
	if got := types.SpellSourceClassSorcerer.String(); got != "class.sorcerer" {
		t.Errorf("expected %q, got %q", "class.sorcerer", got)
	}
}
