package types

// Feature identifies a feature
type FeatureKey string

const (
	// GENERIC
	FeatureUnknown                 FeatureKey = "feature.unknown"
	FeatureExtraAttack             FeatureKey = "feature.generic.extra_attack"
	FeatureSubclassFeature         FeatureKey = "feature.generic.subclass_feature"
	FeatureAbilityScoreImprovement FeatureKey = "feature.generic.ability_score_improvement"
	FeatureUnarmoredDefense        FeatureKey = "feature.generic.unarmored_defense"
	FeatureWeaponMastery           FeatureKey = "feature.generic.weapon_mastery"
	FeatureEpicBoon                FeatureKey = "feature.generic.epic_boon"
	FeatureSpellcasting            FeatureKey = "feature.generic.spellcasting"
	FeatureExpertise               FeatureKey = "feature.generic.expertise"
	FeatureChannelDivinity         FeatureKey = "feature.generic.channel_divinity"
	FeatureEvasion                 FeatureKey = "feature.generic.evasion"
	FeatureFightingStyle           FeatureKey = "feature.generic.fighting_style"

	FeatureOpportunityAttack FeatureKey = "feature.generic.opportunity_attack"
	FeatureUnarmedStrike     FeatureKey = "feature.generic.unarmed_strike"
	FeatureSpellReaction     FeatureKey = "feature.generic.spell_reaction"
	FeatureDash              FeatureKey = "feature.generic.dash"

	// Barbarian
	FeatureRage                 FeatureKey = "feature.barbarian.rage"
	FeatureDangerSense          FeatureKey = "feature.barbarian.danger_sense"
	FeatureRecklessAttack       FeatureKey = "feature.barbarian.reckless_attack"
	FeatureBarbarianSubclass    FeatureKey = "feature.barbarian.barbarian_subclass"
	FeaturePrimalKnowledge      FeatureKey = "feature.barbarian.primal_knowledge"
	FeatureFastMovement         FeatureKey = "feature.barbarian.fast_movement"
	FeatureFeralInstinct        FeatureKey = "feature.barbarian.feral_instinct"
	FeatureInstinctivePounce    FeatureKey = "feature.barbarian.instinctive_pounce"
	FeatureBrutalStrike         FeatureKey = "feature.barbarian.brutal_strike"
	FeatureRelentlessRage       FeatureKey = "feature.barbarian.relentless_rage"
	FeatureImprovedBrutalStrike FeatureKey = "feature.barbarian.improved_brutal_strike"
	FeaturePersistentRage       FeatureKey = "feature.barbarian.persistent_rage"
	FeatureIndomitableMight     FeatureKey = "feature.barbarian.indomitable_might"
	FeaturePrimalChampion       FeatureKey = "feature.barbarian.primal_champion"

	// Bard
	FeatureBardicInspiration   FeatureKey = "feature.bard.bardic_inspiration"
	FeatureJackofAllTrades     FeatureKey = "feature.bard.jack_of_all_trades"
	FeatureBardSubclass        FeatureKey = "feature.bard.bard_subclass"
	FeatureFontofInspiration   FeatureKey = "feature.bard.font_of_inspiration"
	FeatureCountercharm        FeatureKey = "feature.bard.countercharm"
	FeatureMagicalSecrets      FeatureKey = "feature.bard.magical_secrets"
	FeatureSuperiorInspiration FeatureKey = "feature.bard.superior_inspiration"
	FeatureWordsofCreation     FeatureKey = "feature.bard.words_of_creation"

	// Cleric
	FeatureDivineOrder               FeatureKey = "feature.cleric.divine_order"
	FeatureClericSubclass            FeatureKey = "feature.cleric.cleric_subclass"
	FeatureSearUndead                FeatureKey = "feature.cleric.sear_undead"
	FeatureBlessedStrikes            FeatureKey = "feature.cleric.blessed_strikes"
	FeatureDivineIntervention        FeatureKey = "feature.cleric.divine_intervention"
	FeatureImprovedBlessedStrikes    FeatureKey = "feature.cleric.improved_blessed_strikes"
	FeatureGreaterDivineIntervention FeatureKey = "feature.cleric.greater_divine_intervention"

	// Druid
	FeatureDruidic               FeatureKey = "feature.druid.druidic"
	FeaturePrimalOrder           FeatureKey = "feature.druid.primal_order"
	FeatureWildShape             FeatureKey = "feature.druid.wild_shape"
	FeatureWildCompanion         FeatureKey = "feature.druid.wild_companion"
	FeatureDruidSubclass         FeatureKey = "feature.druid.druid_subclass"
	FeatureWildResurgence        FeatureKey = "feature.druid.wild_resurgence"
	FeatureElementalFury         FeatureKey = "feature.druid.elemental_fury"
	FeatureImprovedElementalFury FeatureKey = "feature.druid.improved_elemental_fury"
	FeatureBeastSpells           FeatureKey = "feature.druid.beast_spells"
	FeatureArchdruid             FeatureKey = "feature.druid.archdruid"

	// Fighter
	FeatureSecondWind        FeatureKey = "feature.fighter.second_wind"
	FeatureActionSurge       FeatureKey = "feature.fighter.action_surge"
	FeatureTacticalMind      FeatureKey = "feature.fighter.tactical_mind"
	FeatureFighterSubclass   FeatureKey = "feature.fighter.fighter_subclass"
	FeatureTacticalShift     FeatureKey = "feature.fighter.tactical_shift"
	FeatureIndomitable       FeatureKey = "feature.fighter.indomitable"
	FeatureTacticalMaster    FeatureKey = "feature.fighter.tactical_master"
	FeatureTwoExtraAttacks   FeatureKey = "feature.fighter.two_extra_attacks"
	FeatureStudiedAttacks    FeatureKey = "feature.fighter.studied_attacks"
	FeatureThreeExtraAttacks FeatureKey = "feature.fighter.three_extra_attacks"

	// Monk
	FeatureMartialArts         FeatureKey = "feature.monk.martial_arts"
	FeatureMonksFocus          FeatureKey = "feature.monk.monks_focus"
	FeatureUnarmoredMovement   FeatureKey = "feature.monk.unarmored_movement"
	FeatureUncannyMetabolism   FeatureKey = "feature.monk.uncanny_metabolism"
	FeatureDeflectAttacks      FeatureKey = "feature.monk.deflect_attacks"
	FeatureMonkSubclass        FeatureKey = "feature.monk.monk_subclass"
	FeatureSlowFall            FeatureKey = "feature.monk.slow_fall"
	FeatureStunningStrike      FeatureKey = "feature.monk.stunning_strike"
	FeatureEmpoweredStrikes    FeatureKey = "feature.monk.empowered_strikes"
	FeatureAcrobaticMovement   FeatureKey = "feature.monk.acrobatic_movement"
	FeatureHeightenedFocus     FeatureKey = "feature.monk.heightened_focus"
	FeatureSelfRestoration     FeatureKey = "feature.monk.self_restoration"
	FeatureDeflectEnergy       FeatureKey = "feature.monk.deflect_energy"
	FeatureDisciplinedSurvivor FeatureKey = "feature.monk.disciplined_survivor"
	FeaturePerfectFocus        FeatureKey = "feature.monk.perfect_focus"
	FeatureSuperiorDefense     FeatureKey = "feature.monk.superior_defense"
	FeatureBodyandMind         FeatureKey = "feature.monk.body_and_mind"

	// Paladin
	FeatureLayOnHands       FeatureKey = "feature.paladin.lay_on_hands"
	FeaturePaladinsSmite    FeatureKey = "feature.paladin.paladins_smite"
	FeaturePaladinSubclass  FeatureKey = "feature.paladin.paladin_subclass"
	FeatureFaithfulSteed    FeatureKey = "feature.paladin.faithful_steed"
	FeatureAuraofProtection FeatureKey = "feature.paladin.aura_of_protection"
	FeatureAbjureFoes       FeatureKey = "feature.paladin.abjure_foes"
	FeatureAuraofCourage    FeatureKey = "feature.paladin.aura_of_courage"
	FeatureRadiantStrikes   FeatureKey = "feature.paladin.radiant_strikes"
	FeatureRestoringTouch   FeatureKey = "feature.paladin.restoring_touch"
	FeatureAuraExpansion    FeatureKey = "feature.paladin.aura_expansion"

	// Ranger
	FeatureFavoredEnemy     FeatureKey = "feature.ranger.favored_enemy"
	FeatureDeftExplorer     FeatureKey = "feature.ranger.deft_explorer"
	FeatureRangerSubclass   FeatureKey = "feature.ranger.ranger_subclass"
	FeatureRoving           FeatureKey = "feature.ranger.roving"
	FeatureTireless         FeatureKey = "feature.ranger.tireless"
	FeatureRelentlessHunter FeatureKey = "feature.ranger.relentless_hunter"
	FeatureNaturesVeil      FeatureKey = "feature.ranger.natures_veil"
	FeaturePreciseHunter    FeatureKey = "feature.ranger.precise_hunter"
	FeatureFeralSenses      FeatureKey = "feature.ranger.feral_senses"
	FeatureFoeSlayer        FeatureKey = "feature.ranger.foe_slayer"

	// Rogue
	FeatureSneakAttack           FeatureKey = "feature.rogue.sneak_attack"
	FeatureThievesCant           FeatureKey = "feature.rogue.thieves_cant"
	FeatureCunningAction         FeatureKey = "feature.rogue.cunning_action"
	FeatureRogueSubclass         FeatureKey = "feature.rogue.rogue_subclass"
	FeatureSteadyAim             FeatureKey = "feature.rogue.steady_aim"
	FeatureCunningStrike         FeatureKey = "feature.rogue.cunning_strike"
	FeatureUncannyDodge          FeatureKey = "feature.rogue.uncanny_dodge"
	FeatureReliableTalent        FeatureKey = "feature.rogue.reliable_talent"
	FeatureImprovedCunningStrike FeatureKey = "feature.rogue.improved_cunning_strike"
	FeatureDeviousStrikes        FeatureKey = "feature.rogue.devious_strikes"
	FeatureSlipperyMind          FeatureKey = "feature.rogue.slippery_mind"
	FeatureElusive               FeatureKey = "feature.rogue.elusive"
	FeatureStrokeofLuck          FeatureKey = "feature.rogue.stroke_of_luck"

	// Sorcerer
	FeatureInnateSorcery        FeatureKey = "feature.sorcerer.innate_sorcery"
	FeatureFontofMagic          FeatureKey = "feature.sorcerer.font_of_magic"
	FeatureSorcererSubclass     FeatureKey = "feature.sorcerer.sorcerer_subclass"
	FeatureSorcerousRestoration FeatureKey = "feature.sorcerer.sorcerous_restoration"
	FeatureSorceryIncarnate     FeatureKey = "feature.sorcerer.sorcery_incarnate"
	FeatureMetamagic            FeatureKey = "feature.sorcerer.metamagic"
	FeatureArcaneApotheosis     FeatureKey = "feature.sorcerer.arcane_apotheosis"

	// Warlock
	FeatureEldritchInvocations FeatureKey = "feature.warlock.eldritch_invocations"
	FeaturePactMagic           FeatureKey = "feature.warlock.pact_magic"
	FeatureMagicalCunning      FeatureKey = "feature.warlock.magical_cunning"
	FeatureWarlockSubclass     FeatureKey = "feature.warlock.warlock_subclass"
	FeatureContactPatron       FeatureKey = "feature.warlock.contact_patron"
	FeatureMysticArcanum       FeatureKey = "feature.warlock.mystic_arcanum"
	FeatureEldritchMaster      FeatureKey = "feature.warlock.eldritch_master"

	// Wizard
	FeatureRitualAdept     FeatureKey = "feature.wizard.ritual_adept"
	FeatureArcaneRecovery  FeatureKey = "feature.wizard.arcane_recovery"
	FeatureScholar         FeatureKey = "feature.wizard.scholar"
	FeatureWizardSubclass  FeatureKey = "feature.wizard.wizard_subclass"
	FeatureMemorizeSpell   FeatureKey = "feature.wizard.memorize_spell"
	FeatureSpellMastery    FeatureKey = "feature.wizard.spell_mastery"
	FeatureSignatureSpells FeatureKey = "feature.wizard.signature_spells"

	// Effect applied Features
	FeatureRaging            FeatureKey = "feature.effect.raging"
	FeatureRecklessAttacking FeatureKey = "feature.effect.reckless_attacking"
	FeatureConcentrating     FeatureKey = "feature.effect.concentrating"
	FeatureShielded          FeatureKey = "feature.effect.shielded"

	// Features for the equipment on an actor
	FeatureWeapon FeatureKey = "feature.item.weapon"
	FeatureArmor  FeatureKey = "feature.item.armor"

	// Progression
	FeatureLevelUpAvailable FeatureKey = "feature.progression.level_up_available"

	// Origin Feats
	FeatureAlert               FeatureKey = "feature.origin.alert"
	FeatureMagicInitiateCleric FeatureKey = "feature.origin.magic_initiate_cleric"
	FeatureMagicInitiateWizard FeatureKey = "feature.origin.magic_initiate_wizard"
	FeatureSavageAttacker      FeatureKey = "feature.origin.savage_attacker"
	FeatureSkilled             FeatureKey = "feature.origin.skilled"

	// Species

	// Halfling
	FeatureLucky FeatureKey = "feature.halfling.lucky"

	// Human
	FeatureResourceful FeatureKey = "feature.human.resourceful"

	// Elf
	FeatureFeyAncestry FeatureKey = "feature.elf.fey_ancestry"
)
