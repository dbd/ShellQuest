package types

import (
	"testing"
)

// --- distance ---

func TestTileToFeet(t *testing.T) {
	data := []struct {
		in  DistanceTiles
		out DistanceFeet
	}{
		{0, 0},
		{1, 5},
		{6, 30},
	}
	for _, d := range data {
		if got := TileToFeet(d.in); got != d.out {
			t.Errorf("TileToFeet(%d): expected %d, got %d", d.in, d.out, got)
		}
	}
}

func TestFeetToTiles(t *testing.T) {
	data := []struct {
		in  DistanceFeet
		out DistanceTiles
	}{
		{0, 0},
		{5, 1},
		{30, 6},
	}
	for _, d := range data {
		if got := FeetToTiles(d.in); got != d.out {
			t.Errorf("FeetToTiles(%d): expected %d, got %d", d.in, d.out, got)
		}
	}
}

func TestDistanceFeet_Tiles(t *testing.T) {
	if got := DistanceFeet(30).Tiles(); got != 6 {
		t.Errorf("expected 6, got %d", got)
	}
}

func TestDistanceTiles_Feet(t *testing.T) {
	if got := DistanceTiles(6).Feet(); got != 30 {
		t.Errorf("expected 30, got %d", got)
	}
}

func TestToFeet(t *testing.T) {
	data := []struct {
		in  any
		out DistanceFeet
	}{
		{DistanceFeet(10), 10},
		{DistanceTiles(2), 10},
		{"unknown", 999}, // unknown type returns sentinel
	}
	for _, d := range data {
		if got := ToFeet(d.in); got != d.out {
			t.Errorf("ToFeet(%v): expected %d, got %d", d.in, d.out, got)
		}
	}
}

func TestToTiles(t *testing.T) {
	data := []struct {
		in  any
		out DistanceTiles
	}{
		{DistanceTiles(3), 3},
		{DistanceFeet(15), 3},
		{"unknown", 999},
	}
	for _, d := range data {
		if got := ToTiles(d.in); got != d.out {
			t.Errorf("ToTiles(%v): expected %d, got %d", d.in, d.out, got)
		}
	}
}

// --- duration ---

func TestDuration_String(t *testing.T) {
	data := []struct {
		in  Duration
		out string
	}{
		{DurationInstaneous, "Instaneous"},
		{DurationOneMinute, "1 Minute"},
		{DurationTenMinute, "10 Minutes"},
		{DurationOneHour, "1 Hour"},
		{DurationTwentyFourHour, "24 Hours"},
		{DurationIndefinite, "Unknown"}, // hits default
	}
	for _, d := range data {
		if got := d.in.String(); got != d.out {
			t.Errorf("Duration(%d).String(): expected %q, got %q", d.in, d.out, got)
		}
	}
}

func TestDuration_Ticks(t *testing.T) {
	data := []struct {
		in  Duration
		out Tick
	}{
		{DurationInstaneous, 0},
		{DurationOneMinute, 10},
		{DurationTenMinute, 100},
		{DurationOneHour, 600},
		{DurationTwentyFourHour, 14400},
		{DurationIndefinite, 0}, // hits default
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
		in  Stat
		out string
	}{
		{Strength, "Strength"},
		{Dexterity, "Dexterity"},
		{Constitution, "Constitution"},
		{Intelligence, "Intelligence"},
		{Wisdom, "Wisdom"},
		{Charisma, "Charisma"},
		{Stat(99), "Unknown"},
	}
	for _, d := range data {
		if got := d.in.String(); got != d.out {
			t.Errorf("Stat(%d).String(): expected %q, got %q", d.in, d.out, got)
		}
	}
}

func TestStat_Abbr(t *testing.T) {
	data := []struct {
		in  Stat
		out string
	}{
		{Strength, "STR"},
		{Dexterity, "DEX"},
		{Constitution, "CON"},
		{Intelligence, "INT"},
		{Wisdom, "WIS"},
		{Charisma, "CHA"},
		{Stat(99), "???"},
	}
	for _, d := range data {
		if got := d.in.Abbr(); got != d.out {
			t.Errorf("Stat(%d).Abbr(): expected %q, got %q", d.in, d.out, got)
		}
	}
}

func TestStats_Get(t *testing.T) {
	s := Stats{Str: 16, Dex: 14, Con: 12, Int: 10, Wis: 8, Cha: 6}
	data := []struct {
		stat Stat
		out  int
	}{
		{Strength, 16},
		{Dexterity, 14},
		{Constitution, 12},
		{Intelligence, 10},
		{Wisdom, 8},
		{Charisma, 6},
		{Stat(99), 10}, // default
	}
	for _, d := range data {
		if got := s.Get(d.stat); got != d.out {
			t.Errorf("Stats.Get(%s): expected %d, got %d", d.stat, d.out, got)
		}
	}
}

func TestStats_Modifier(t *testing.T) {
	// Test stats >= 10 (no adjustment)
	s := Stats{Str: 20, Dex: 14, Con: 10, Int: 8, Wis: 12, Cha: 1}
	data := []struct {
		stat Stat
		out  int
	}{
		{Strength, 5},      // (20-10)/2
		{Dexterity, 2},     // (14-10)/2
		{Constitution, 0},  // (10-10)/2
		{Intelligence, -1}, // 8 < 10 → 8-1=7; (7-10)/2 = -1
		{Wisdom, 1},        // (12-10)/2
		{Charisma, -5},     // 1 < 10 → 1-1=0; (0-10)/2 = -5
		{Stat(99), 0},      // default
	}
	for _, d := range data {
		if got := s.Modifier(d.stat); got != d.out {
			t.Errorf("Stats.Modifier(%s): expected %d, got %d", d.stat, d.out, got)
		}
	}

	// Test each stat < 10 to cover the adjustment branch
	below10 := Stats{Str: 8, Dex: 8, Con: 8, Int: 14, Wis: 8, Cha: 14}
	belowCases := []struct {
		stat Stat
		out  int
	}{
		{Strength, -1},     // 8 < 10 → 7; (7-10)/2 = -1
		{Dexterity, -1},    // 8 < 10 → 7; (7-10)/2 = -1
		{Constitution, -1}, // 8 < 10 → 7; (7-10)/2 = -1
		{Wisdom, -1},       // 8 < 10 → 7; (7-10)/2 = -1
	}
	for _, d := range belowCases {
		if got := below10.Modifier(d.stat); got != d.out {
			t.Errorf("Stats.Modifier(%s) <10: expected %d, got %d", d.stat, d.out, got)
		}
	}
}

// --- tags ---

func TestTags_HasAddRemove(t *testing.T) {
	tags := make(Tags)
	tag := DamageSlashing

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
	if got := DamageSlashing.String(); got != "tag.damage.slashing" {
		t.Errorf("expected %q, got %q", "slashing", got)
	}
}

func TestWeaponSkill_String(t *testing.T) {
	if got := WeaponFinesse.String(); got != "tag.weapon.finesse" {
		t.Errorf("expected %q, got %q", "finesse", got)
	}
}

func TestAttackType_String(t *testing.T) {
	if got := AttackMelee.String(); got != "tag.attack.melee" {
		t.Errorf("expected %q, got %q", "melee", got)
	}
}

// --- pos ---

func TestPos_Add(t *testing.T) {
	p := Pos{X: 1, Y: 2}
	got := p.Add(Pos{X: 3, Y: 4})
	if got.X != 4 || got.Y != 6 {
		t.Errorf("expected {4,6}, got %v", got)
	}
}

func TestPos_AddXY(t *testing.T) {
	p := Pos{X: 1, Y: 2}
	got := p.AddXY(3, 4)
	if got.X != 4 || got.Y != 6 {
		t.Errorf("expected {4,6}, got %v", got)
	}
}

func TestPos_Adjacent8(t *testing.T) {
	p := Pos{X: 5, Y: 5}
	adj := p.Adjacent8()
	if len(adj) != 8 {
		t.Errorf("expected 8 adjacent positions, got %d", len(adj))
	}
}

func TestPos_Adjacent4(t *testing.T) {
	p := Pos{X: 5, Y: 5}
	adj := p.Adjacent4()
	if len(adj) != 4 {
		t.Errorf("expected 4 adjacent positions, got %d", len(adj))
	}
}

func TestPos_Equals(t *testing.T) {
	data := []struct {
		a, b Pos
		out  bool
	}{
		{Pos{1, 2}, Pos{1, 2}, true},
		{Pos{1, 2}, Pos{1, 3}, false},
	}
	for _, d := range data {
		if got := d.a.Equals(d.b); got != d.out {
			t.Errorf("Equals(%v, %v): expected %t, got %t", d.a, d.b, d.out, got)
		}
	}
}

func TestPos_IsAdjacent8(t *testing.T) {
	p := Pos{X: 5, Y: 5}
	data := []struct {
		q   Pos
		out bool
	}{
		{Pos{6, 5}, true},  // east
		{Pos{6, 6}, true},  // diagonal
		{Pos{5, 5}, false}, // self
		{Pos{7, 5}, false}, // two away
	}
	for _, d := range data {
		if got := p.IsAdjacent8(d.q); got != d.out {
			t.Errorf("IsAdjacent8(%v): expected %t, got %t", d.q, d.out, got)
		}
	}
}

// --- id ---

func TestNewIDs_Unique(t *testing.T) {
	a1 := NewActorID()
	a2 := NewActorID()
	if a1 == a2 {
		t.Error("NewActorID: expected unique IDs")
	}

	f1 := NewFeatureInstanceID()
	f2 := NewFeatureInstanceID()
	if f1 == f2 {
		t.Error("NewFeatureInstanceID: expected unique IDs")
	}

	c1 := NewClassInstanceID()
	c2 := NewClassInstanceID()
	if c1 == c2 {
		t.Error("NewClassInstanceID: expected unique IDs")
	}

	s1 := NewCastInstanceID()
	s2 := NewCastInstanceID()
	if s1 == s2 {
		t.Error("NewCastInstanceID: expected unique IDs")
	}

	i1 := NewItemInstanceID()
	i2 := NewItemInstanceID()
	if i1 == i2 {
		t.Error("NewItemInstanceID: expected unique IDs")
	}
}

// --- action ---

func TestActionType_String(t *testing.T) {
	data := []struct {
		in  ActionType
		out string
	}{
		{ActionAttack, "Attack"},
		{ActionCast, "Cast"},
		{ActionUseItem, "UseItem"},
		{ActionDash, "Dash"},
		{ActionDisengage, "Disengage"},
		{ActionDodge, "Dodge"},
		{ActionHelp, "Help"},
		{ActionHide, "Hide"},
		{ActionReady, "Ready"},
		{ActionSearch, "Search"},
		{ActionMove, "Move"},
		{ActionActivate, "Activate"},
		{ActionType(99), "Unknown"},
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
		out ClassKey
	}{
		{"class.barbarian", ClassBarbarian},
		{"class.bard", ClassBard},
		{"class.cleric", ClassCleric},
		{"class.druid", ClassDruid},
		{"class.fighter", ClassFighter},
		{"class.monk", ClassMonk},
		{"class.paladin", ClassPaladin},
		{"class.ranger", ClassRanger},
		{"class.rogue", ClassRogue},
		{"class.sorcerer", ClassSorcerer},
		{"class.warlock", ClassWarlock},
		{"class.wizard", ClassWizard},
		{"class.unknown", ClassUnknown},
		{"nope", ClassUnknown},
	}
	for _, d := range data {
		if got := ClassKeyFromString(d.in); got != d.out {
			t.Errorf("ClassKeyFromString(%q): expected %q, got %q", d.in, d.out, got)
		}
	}
}

// --- items ---

func TestItemCategory_String(t *testing.T) {
	data := []struct {
		in  ItemCategory
		out string
	}{
		{ItemWeapon, "Weapon"},
		{ItemArmor, "Armor"},
		{ItemScroll, "Scroll"},
		{ItemTool, "Tool"},
		{ItemContainer, "Container"},
		{ItemPotion, "Potion"},
		{ItemAmmo, "Ammo"},
		{ItemConsumable, "Consumable"},
		{ItemItem, "Item"},
		{ItemCategory("bogus"), "Unknown"},
	}
	for _, d := range data {
		if got := d.in.String(); got != d.out {
			t.Errorf("ItemCategory(%q).String(): expected %q, got %q", string(d.in), d.out, got)
		}
	}
}

func TestWeaponCategory_String(t *testing.T) {
	data := []struct {
		in  WeaponCategory
		out string
	}{
		{WeaponCategorySimple, "Simple"},
		{WeaponCategoryMartial, "Martial"},
		{WeaponCategory("bogus"), "Unknown"},
	}
	for _, d := range data {
		if got := d.in.String(); got != d.out {
			t.Errorf("WeaponCategory(%q).String(): expected %q, got %q", string(d.in), d.out, got)
		}
	}
}

// stubItem satisfies the Item interface for Inventory tests.
type stubItem struct {
	id       ItemInstanceID
	name     string
	category ItemCategory
}

func (s *stubItem) ID() ItemInstanceID { return s.id }
func (s *stubItem) Name() string       { return s.name }
func (s *stubItem) Type() ItemCategory { return s.category }
func (s *stubItem) Rarity() Rarity     { return RarityCommon }
func (s *stubItem) Weight() int        { return 1 }
func (s *stubItem) ToParams() Params   { return nil }
func (s *stubItem) Key() ItemKey       { return "" }

func TestInventory_GetItem(t *testing.T) {
	a := &stubItem{id: 10, name: "sword"}
	b := &stubItem{id: 20, name: "shield"}
	var ia Item = a
	var ib Item = b
	inv := Inventory{&ia, &ib}

	if got := inv.GetItem(10); got == nil || got.Name() != "sword" {
		t.Errorf("GetItem(10): expected sword, got %v", got)
	}
	if got := inv.GetItem(99); got != nil {
		t.Errorf("GetItem(99): expected nil, got %v", got)
	}
}

// --- effect ---

func TestEffect_Tick_Normal(t *testing.T) {
	e := Effect{Type: EffectBlinded, Ticks: 2}
	if e.Tick() {
		t.Error("expected false on first tick (Ticks→1)")
	}
	if !e.Tick() {
		t.Error("expected true on second tick (Ticks→0)")
	}
}

func TestEffect_Tick_Expires(t *testing.T) {
	e := Effect{Type: EffectBlinded, Ticks: 1}
	if !e.Tick() {
		t.Error("expected true when ticks reach 0")
	}
}

func TestEffect_Tick_Indefinite(t *testing.T) {
	e := Effect{Type: EffectBlinded, Duration: DurationIndefinite, Ticks: 1}
	if e.Tick() {
		t.Error("expected false for indefinite duration")
	}
}

// --- spells ---

func TestSpellSourceKey_String(t *testing.T) {
	if got := SpellSourceClassSorcerer.String(); got != "class.sorcerer" {
		t.Errorf("expected %q, got %q", "class.sorcerer", got)
	}
}
