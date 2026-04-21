package testutil

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// StubArmorItem is a minimal items.Armor implementation for tests.
type StubArmorItem struct {
	ItemName string
	ItemAC   int
}

func (s *StubArmorItem) ID() types.ItemInstanceID      { return 1 }
func (s *StubArmorItem) Name() string                  { return s.ItemName }
func (s *StubArmorItem) Type() types.ItemCategory      { return types.ItemArmor }
func (s *StubArmorItem) Rarity() types.Rarity          { return types.RarityCommon }
func (s *StubArmorItem) Weight() int                   { return 10 }
func (s *StubArmorItem) Category() types.ArmorCategory { return types.ArmorCategoryLight }
func (s *StubArmorItem) AC() int                       { return s.ItemAC }
func (s *StubArmorItem) Strength() int                 { return 0 }
func (s *StubArmorItem) Stealth() bool                 { return false }
func (s *StubArmorItem) Tags() types.Tags              { return nil }
func (s *StubArmorItem) ToParams() types.Params        { return nil }
func (s *StubArmorItem) Key() types.ItemKey            { return "" }

// StubWeaponItem is a minimal items.Weapon implementation for tests.
type StubWeaponItem struct {
	ItemName   string
	ItemDamage int
	ItemToHit  int
	ItemDice   dice.Dice
}

func (s *StubWeaponItem) ID() types.ItemInstanceID                        { return 2 }
func (s *StubWeaponItem) Name() string                                    { return s.ItemName }
func (s *StubWeaponItem) Type() types.ItemCategory                        { return types.ItemWeapon }
func (s *StubWeaponItem) Rarity() types.Rarity                            { return types.RarityCommon }
func (s *StubWeaponItem) Weight() int                                     { return 3 }
func (s *StubWeaponItem) Category() types.WeaponCategory                  { return types.WeaponCategoryMartial }
func (s *StubWeaponItem) Range() (types.DistanceFeet, types.DistanceFeet) { return 5, 10 }
func (s *StubWeaponItem) ToHit() int                                      { return s.ItemToHit }
func (s *StubWeaponItem) BaseDamage() int                                 { return s.ItemDamage }
func (s *StubWeaponItem) RollDamage() dice.Dice                           { return s.ItemDice }
func (s *StubWeaponItem) Tags() types.Tags                                { return nil }
func (s *StubWeaponItem) ToParams() types.Params                          { return nil }
func (s *StubWeaponItem) Key() types.ItemKey                              { return "" }
func (s *StubWeaponItem) TargetSpec() targeting.TargetSpec                { return targeting.TargetSpec{} }
