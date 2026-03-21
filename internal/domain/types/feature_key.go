package types

// Feature identifies a feature
type FeatureKey string

const (
	// GENERIC
	FeatureUnknown                 FeatureKey = "feature.unknown"
	FeatureExtraAttack             FeatureKey = "feature.extra_attack"
	FeatureSubclassFeature         FeatureKey = "feature.subclass_feature"
	FeatureAbilityScoreImprovement FeatureKey = "feature.ability_score_improvement"
	FeatureUnarmoredDefense        FeatureKey = "feature.unarmored_defense"
	FeatureWeaponMastery           FeatureKey = "feature.weapon_mastery"
	FeatureEpicBoon                FeatureKey = "feature.epic_boon"
	FeatureSpellcasting            FeatureKey = "feature.spellcasting"
	FeatureExpertise               FeatureKey = "feature.expertise"
	FeatureChannelDivinity         FeatureKey = "feature.channel_divinity"
	FeatureEvasion                 FeatureKey = "feature.evasion"
	FeatureFightingStyle           FeatureKey = "feature.fighting_style"

	FeatureOpportunityAttack FeatureKey = "feature.opportunity_attack"

	// Barbarian
	FeatureRage                 FeatureKey = "feature.rage"
	FeatureDangerSense          FeatureKey = "feature.danger_sense"
	FeatureRecklessAttack       FeatureKey = "feature.reckless_attack"
	FeatureBarbarianSubclass    FeatureKey = "feature.barbarian_subclass"
	FeaturePrimalKnowledge      FeatureKey = "feature.primal_knowledge"
	FeatureFastMovement         FeatureKey = "feature.fast_movement"
	FeatureFeralInstinct        FeatureKey = "feature.feral_instinct"
	FeatureInstinctivePounce    FeatureKey = "feature.instinctive_pounce"
	FeatureBrutalStrike         FeatureKey = "feature.brutal_strike"
	FeatureRelentlessRage       FeatureKey = "feature.relentless_rage"
	FeatureImprovedBrutalStrike FeatureKey = "feature.improved_brutal_strike"
	FeaturePersistentRage       FeatureKey = "feature.persistent_rage"
	FeatureIndomitableMight     FeatureKey = "feature.indomitable_might"
	FeaturePrimalChampion       FeatureKey = "feature.primal_champion"

	// Bard
	FeatureBardicInspiration   FeatureKey = "feature.bardic_inspiration"
	FeatureJackofAllTrades     FeatureKey = "feature.jack_of_all_trades"
	FeatureBardSubclass        FeatureKey = "feature.bard_subclass"
	FeatureFontofInspiration   FeatureKey = "feature.font_of_inspiration"
	FeatureCountercharm        FeatureKey = "feature.countercharm"
	FeatureMagicalSecrets      FeatureKey = "feature.magical_secrets"
	FeatureSuperiorInspiration FeatureKey = "feature.superior_inspiration"
	FeatureWordsofCreation     FeatureKey = "feature.words_of_creation"

	// Cleric
	FeatureDivineOrder               FeatureKey = "feature.divine_order"
	FeatureClericSubclass            FeatureKey = "feature.cleric_subclass"
	FeatureSearUndead                FeatureKey = "feature.sear_undead"
	FeatureBlessedStrikes            FeatureKey = "feature.blessed_strikes"
	FeatureDivineIntervention        FeatureKey = "feature.divine_intervention"
	FeatureImprovedBlessedStrikes    FeatureKey = "feature.improved_blessed_strikes"
	FeatureGreaterDivineIntervention FeatureKey = "feature.greater_divine_intervention"

	// Druid
	FeatureDruidic               FeatureKey = "feature.druidic"
	FeaturePrimalOrder           FeatureKey = "feature.primal_order"
	FeatureWildShape             FeatureKey = "feature.wild_shape"
	FeatureWildCompanion         FeatureKey = "feature.wild_companion"
	FeatureDruidSubclass         FeatureKey = "feature.druid_subclass"
	FeatureWildResurgence        FeatureKey = "feature.wild_resurgence"
	FeatureElementalFury         FeatureKey = "feature.elemental_fury"
	FeatureImprovedElementalFury FeatureKey = "feature.improved_elemental_fury"
	FeatureBeastSpells           FeatureKey = "feature.beast_spells"
	FeatureArchdruid             FeatureKey = "feature.archdruid"

	// Fighter
	FeatureSecondWind        FeatureKey = "feature.second_wind"
	FeatureActionSurge       FeatureKey = "feature.action_surge"
	FeatureTacticalMind      FeatureKey = "feature.tactical_mind"
	FeatureFighterSubclass   FeatureKey = "feature.fighter_subclass"
	FeatureTacticalShift     FeatureKey = "feature.tactical_shift"
	FeatureIndomitable       FeatureKey = "feature.indomitable"
	FeatureTacticalMaster    FeatureKey = "feature.tactical_master"
	FeatureTwoExtraAttacks   FeatureKey = "feature.two_extra_attacks"
	FeatureStudiedAttacks    FeatureKey = "feature.studied_attacks"
	FeatureThreeExtraAttacks FeatureKey = "feature.three_extra_attacks"

	// Monk
	FeatureMartialArts         FeatureKey = "feature.martial_arts"
	FeatureMonksFocus          FeatureKey = "feature.monks_focus"
	FeatureUnarmoredMovement   FeatureKey = "feature.unarmored_movement"
	FeatureUncannyMetabolism   FeatureKey = "feature.uncanny_metabolism"
	FeatureDeflectAttacks      FeatureKey = "feature.deflect_attacks"
	FeatureMonkSubclass        FeatureKey = "feature.monk_subclass"
	FeatureSlowFall            FeatureKey = "feature.slow_fall"
	FeatureStunningStrike      FeatureKey = "feature.stunning_strike"
	FeatureEmpoweredStrikes    FeatureKey = "feature.empowered_strikes"
	FeatureAcrobaticMovement   FeatureKey = "feature.acrobatic_movement"
	FeatureHeightenedFocus     FeatureKey = "feature.heightened_focus"
	FeatureSelfRestoration     FeatureKey = "feature.self_restoration"
	FeatureDeflectEnergy       FeatureKey = "feature.deflect_energy"
	FeatureDisciplinedSurvivor FeatureKey = "feature.disciplined_survivor"
	FeaturePerfectFocus        FeatureKey = "feature.perfect_focus"
	FeatureSuperiorDefense     FeatureKey = "feature.superior_defense"
	FeatureBodyandMind         FeatureKey = "feature.body_and_mind"

	// Paladin
	FeatureLayOnHands       FeatureKey = "feature.lay_on_hands"
	FeaturePaladinsSmite    FeatureKey = "feature.paladins_smite"
	FeaturePaladinSubclass  FeatureKey = "feature.paladin_subclass"
	FeatureFaithfulSteed    FeatureKey = "feature.faithful_steed"
	FeatureAuraofProtection FeatureKey = "feature.aura_of_protection"
	FeatureAbjureFoes       FeatureKey = "feature.abjure_foes"
	FeatureAuraofCourage    FeatureKey = "feature.aura_of_courage"
	FeatureRadiantStrikes   FeatureKey = "feature.radiant_strikes"
	FeatureRestoringTouch   FeatureKey = "feature.restoring_touch"
	FeatureAuraExpansion    FeatureKey = "feature.aura_expansion"

	// Ranger
	FeatureFavoredEnemy     FeatureKey = "feature.favored_enemy"
	FeatureDeftExplorer     FeatureKey = "feature.deft_explorer"
	FeatureRangerSubclass   FeatureKey = "feature.ranger_subclass"
	FeatureRoving           FeatureKey = "feature.roving"
	FeatureTireless         FeatureKey = "feature.tireless"
	FeatureRelentlessHunter FeatureKey = "feature.relentless_hunter"
	FeatureNaturesVeil      FeatureKey = "feature.natures_veil"
	FeaturePreciseHunter    FeatureKey = "feature.precise_hunter"
	FeatureFeralSenses      FeatureKey = "feature.feral_senses"
	FeatureFoeSlayer        FeatureKey = "feature.foe_slayer"

	// Rogue
	FeatureSneakAttack           FeatureKey = "feature.sneak_attack"
	FeatureThievesCant           FeatureKey = "feature.thieves_cant"
	FeatureCunningAction         FeatureKey = "feature.cunning_action"
	FeatureRogueSubclass         FeatureKey = "feature.rogue_subclass"
	FeatureSteadyAim             FeatureKey = "feature.steady_aim"
	FeatureCunningStrike         FeatureKey = "feature.cunning_strike"
	FeatureUncannyDodge          FeatureKey = "feature.uncanny_dodge"
	FeatureReliableTalent        FeatureKey = "feature.reliable_talent"
	FeatureImprovedCunningStrike FeatureKey = "feature.improved_cunning_strike"
	FeatureDeviousStrikes        FeatureKey = "feature.devious_strikes"
	FeatureSlipperyMind          FeatureKey = "feature.slippery_mind"
	FeatureElusive               FeatureKey = "feature.elusive"
	FeatureStrokeofLuck          FeatureKey = "feature.stroke_of_luck"

	// Sorcerer
	FeatureInnateSorcery        FeatureKey = "feature.innate_sorcery"
	FeatureFontofMagic          FeatureKey = "feature.font_of_magic"
	FeatureSorcererSubclass     FeatureKey = "feature.sorcerer_subclass"
	FeatureSorcerousRestoration FeatureKey = "feature.sorcerous_restoration"
	FeatureSorceryIncarnate     FeatureKey = "feature.sorcery_incarnate"
	FeatureMetamagic            FeatureKey = "feature.metamagic"
	FeatureArcaneApotheosis     FeatureKey = "feature.arcane_apotheosis"

	// Warlock
	FeatureEldritchInvocations FeatureKey = "feature.eldritch_invocations"
	FeaturePactMagic           FeatureKey = "feature.pact_magic"
	FeatureMagicalCunning      FeatureKey = "feature.magical_cunning"
	FeatureWarlockSubclass     FeatureKey = "feature.warlock_subclass"
	FeatureContactPatron       FeatureKey = "feature.contact_patron"
	FeatureMysticArcanum       FeatureKey = "feature.mystic_arcanum"
	FeatureEldritchMaster      FeatureKey = "feature.eldritch_master"

	// Wizard
	FeatureRitualAdept     FeatureKey = "feature.ritual_adept"
	FeatureArcaneRecovery  FeatureKey = "feature.arcane_recovery"
	FeatureScholar         FeatureKey = "feature.scholar"
	FeatureWizardSubclass  FeatureKey = "feature.wizard_subclass"
	FeatureMemorizeSpell   FeatureKey = "feature.memorize_spell"
	FeatureSpellMastery    FeatureKey = "feature.spell_mastery"
	FeatureSignatureSpells FeatureKey = "feature.signature_spells"

	// Effect applied Features
	FeatureRaging FeatureKey = "feature.raging"

	// Features for the equipment on an actor
	FeatureWeapon FeatureKey = "feature.weapon"
	FeatureArmor  FeatureKey = "feature.armor"
)
