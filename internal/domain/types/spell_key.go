package types

import "fmt"

// Feature identifies a feature
type SpellKey string

const (
	// Cantrip
	SpellAcidSplash       SpellKey = "spell.acid_splash"
	SpellChillTouch       SpellKey = "spell.chill_touch"
	SpellDancingLights    SpellKey = "spell.dancing_lights"
	SpellDruidcraft       SpellKey = "spell.druidcraft"
	SpellEldritchBlast    SpellKey = "spell.eldritch_blast"
	SpellElementalism     SpellKey = "spell.elementalism"
	SpellFireBolt         SpellKey = "spell.fire_bolt"
	SpellGuidance         SpellKey = "spell.guidance"
	SpellLight            SpellKey = "spell.light"
	SpellMageHand         SpellKey = "spell.mage_hand"
	SpellMending          SpellKey = "spell.mending"
	SpellMessage          SpellKey = "spell.message"
	SpellMinorIllusion    SpellKey = "spell.minor_illusion"
	SpellPoisonSpray      SpellKey = "spell.poison_spray"
	SpellPrestidigitation SpellKey = "spell.prestidigitation"
	SpellProduceFlame     SpellKey = "spell.produce_flame"
	SpellRayOfFrost       SpellKey = "spell.ray_of_frost"
	SpellResistance       SpellKey = "spell.resistance"
	SpellSacredFlame      SpellKey = "spell.sacred_flame"
	SpellShillelagh       SpellKey = "spell.shillelagh"
	SpellShockingGrasp    SpellKey = "spell.shocking_grasp"
	SpellSorcerousBurst   SpellKey = "spell.sorcerous_burst"
	SpellSpareTheDying    SpellKey = "spell.spare_the_dying"
	SpellStarryWisp       SpellKey = "spell.starry_wisp"
	SpellThaumaturgy      SpellKey = "spell.thaumaturgy"
	SpellTrueStrike       SpellKey = "spell.true_strike"
	SpellViciousMockery   SpellKey = "spell.vicious_mockery"

	// Level 1
	SpellAlarm                     SpellKey = "spell.alarm"
	SpellAnimalFriendship          SpellKey = "spell.animal_friendship"
	SpellBane                      SpellKey = "spell.bane"
	SpellBless                     SpellKey = "spell.bless"
	SpellBurningHands              SpellKey = "spell.burning_hands"
	SpellCharmPerson               SpellKey = "spell.charm_person"
	SpellChromaticOrb              SpellKey = "spell.chromatic_orb"
	SpellColorSpray                SpellKey = "spell.color_spray"
	SpellCommand                   SpellKey = "spell.command"
	SpellComprehendLanguages       SpellKey = "spell.comprehend_languages"
	SpellCreateOrDestroyWater      SpellKey = "spell.create_or_destroy_water"
	SpellCureWounds                SpellKey = "spell.cure_wounds"
	SpellDetectEvilAndGood         SpellKey = "spell.detect_evil_and_good"
	SpellDetectMagic               SpellKey = "spell.detect_magic"
	SpellDetectPoisonAndDisease    SpellKey = "spell.detect_poison_and_disease"
	SpellDisguiseSelf              SpellKey = "spell.disguise_self"
	SpellDissonantWhispers         SpellKey = "spell.dissonant_whispers"
	SpellDivineFavor               SpellKey = "spell.divine_favor"
	SpellDivineSmite               SpellKey = "spell.divine_smite"
	SpellEnsnaringStrike           SpellKey = "spell.ensnaring_strike"
	SpellEntangle                  SpellKey = "spell.entangle"
	SpellExpeditiousRetreat        SpellKey = "spell.expeditious_retreat"
	SpellFaerieFire                SpellKey = "spell.faerie_fire"
	SpellFalseLife                 SpellKey = "spell.false_life"
	SpellFeatherFall               SpellKey = "spell.feather_fall"
	SpellFindFamiliar              SpellKey = "spell.find_familiar"
	SpellFloatingDisk              SpellKey = "spell.floating_disk"
	SpellFogCloud                  SpellKey = "spell.fog_cloud"
	SpellGoodberry                 SpellKey = "spell.goodberry"
	SpellGrease                    SpellKey = "spell.grease"
	SpellGuidingBolt               SpellKey = "spell.guiding_bolt"
	SpellHealingWord               SpellKey = "spell.healing_word"
	SpellHellishRebuke             SpellKey = "spell.hellish_rebuke"
	SpellHeroism                   SpellKey = "spell.heroism"
	SpellHex                       SpellKey = "spell.hex"
	SpellHideousLaughter           SpellKey = "spell.hideous_laughter"
	SpellHuntersMark               SpellKey = "spell.hunters_mark"
	SpellIceKnife                  SpellKey = "spell.ice_knife"
	SpellIdentify                  SpellKey = "spell.identify"
	SpellIllusoryScript            SpellKey = "spell.illusory_script"
	SpellInflictWounds             SpellKey = "spell.inflict_wounds"
	SpellJump                      SpellKey = "spell.jump"
	SpellLongstrider               SpellKey = "spell.longstrider"
	SpellMageArmor                 SpellKey = "spell.mage_armor"
	SpellMagicMissile              SpellKey = "spell.magic_missile"
	SpellProtectionFromEvilAndGood SpellKey = "spell.protection_from_evil_and_good"
	SpellPurifyFoodAndDrink        SpellKey = "spell.purify_food_and_drink"
	SpellRayOfSickness             SpellKey = "spell.ray_of_sickness"
	SpellSanctuary                 SpellKey = "spell.sanctuary"
	SpellSearingSmite              SpellKey = "spell.searing_smite"
	SpellShield                    SpellKey = "spell.shield"
	SpellShieldOfFaith             SpellKey = "spell.shield_of_faith"
	SpellSilentImage               SpellKey = "spell.silent_image"
	SpellSleep                     SpellKey = "spell.sleep"
	SpellSpeakWithAnimals          SpellKey = "spell.speak_with_animals"
	SpellThunderwave               SpellKey = "spell.thunderwave"
	SpellUnseenServant             SpellKey = "spell.unseen_servant"

	// Level 2
	SpellAcidArrow             SpellKey = "spell.acid_arrow"
	SpellAid                   SpellKey = "spell.aid"
	SpellAlterSelf             SpellKey = "spell.alter_self"
	SpellAnimalMessenger       SpellKey = "spell.animal_messenger"
	SpellArcaneLock            SpellKey = "spell.arcane_lock"
	SpellArcanistsMagicAura    SpellKey = "spell.arcanists_magic_aura"
	SpellAugury                SpellKey = "spell.augury"
	SpellBarkskin              SpellKey = "spell.barkskin"
	SpellBlindnessDeafness     SpellKey = "spell.blindness_deafness"
	SpellBlur                  SpellKey = "spell.blur"
	SpellCalmEmotions          SpellKey = "spell.calm_emotions"
	SpellContinualFlame        SpellKey = "spell.continual_flame"
	SpellDarkness              SpellKey = "spell.darkness"
	SpellDarkvision            SpellKey = "spell.darkvision"
	SpellDetectThoughts        SpellKey = "spell.detect_thoughts"
	SpellDragonsBreath         SpellKey = "spell.dragons_breath"
	SpellEnhanceAbility        SpellKey = "spell.enhance_ability"
	SpellEnlargeReduce         SpellKey = "spell.enlarge_reduce"
	SpellEnthrall              SpellKey = "spell.enthrall"
	SpellFindSteed             SpellKey = "spell.find_steed"
	SpellFindTraps             SpellKey = "spell.find_traps"
	SpellFlameBlade            SpellKey = "spell.flame_blade"
	SpellFlamingSphere         SpellKey = "spell.flaming_sphere"
	SpellGentleRepose          SpellKey = "spell.gentle_repose"
	SpellGustOfWind            SpellKey = "spell.gust_of_wind"
	SpellHeatMetal             SpellKey = "spell.heat_metal"
	SpellHoldPerson            SpellKey = "spell.hold_person"
	SpellInvisibility          SpellKey = "spell.invisibility"
	SpellKnock                 SpellKey = "spell.knock"
	SpellLesserRestoration     SpellKey = "spell.lesser_restoration"
	SpellLevitate              SpellKey = "spell.levitate"
	SpellLocateAnimalsOrPlants SpellKey = "spell.locate_animals_or_plants"
	SpellLocateObject          SpellKey = "spell.locate_object"
	SpellMagicMouth            SpellKey = "spell.magic_mouth"
	SpellMagicWeapon           SpellKey = "spell.magic_weapon"
	SpellMindSpike             SpellKey = "spell.mind_spike"
	SpellMirrorImage           SpellKey = "spell.mirror_image"
	SpellMistyStep             SpellKey = "spell.misty_step"
	SpellMoonbeam              SpellKey = "spell.moonbeam"
	SpellPassWithoutTrace      SpellKey = "spell.pass_without_trace"
	SpellPhantasmalForce       SpellKey = "spell.phantasmal_force"
	SpellPrayerOfHealing       SpellKey = "spell.prayer_of_healing"
	SpellProtectionFromPoison  SpellKey = "spell.protection_from_poison"
	SpellRayOfEnfeeblement     SpellKey = "spell.ray_of_enfeeblement"
	SpellRopeTrick             SpellKey = "spell.rope_trick"
	SpellScorchingRay          SpellKey = "spell.scorching_ray"
	SpellSeeInvisibility       SpellKey = "spell.see_invisibility"
	SpellShatter               SpellKey = "spell.shatter"
	SpellShiningSmite          SpellKey = "spell.shining_smite"
	SpellSilence               SpellKey = "spell.silence"
	SpellSpiderClimb           SpellKey = "spell.spider_climb"
	SpellSpikeGrowth           SpellKey = "spell.spike_growth"
	SpellSpiritualWeapon       SpellKey = "spell.spiritual_weapon"
	SpellSuggestion            SpellKey = "spell.suggestion"
	SpellWardingBond           SpellKey = "spell.warding_bond"
	SpellWeb                   SpellKey = "spell.web"

	// Level 3
	SpellAnimateDead          SpellKey = "spell.animate_dead"
	SpellBeaconOfHope         SpellKey = "spell.beacon_of_hope"
	SpellBestowCurse          SpellKey = "spell.bestow_curse"
	SpellBlink                SpellKey = "spell.blink"
	SpellCallLightning        SpellKey = "spell.call_lightning"
	SpellClairvoyance         SpellKey = "spell.clairvoyance"
	SpellConjureAnimals       SpellKey = "spell.conjure_animals"
	SpellCounterspell         SpellKey = "spell.counterspell"
	SpellCreateFoodAndWater   SpellKey = "spell.create_food_and_water"
	SpellDaylight             SpellKey = "spell.daylight"
	SpellDispelMagic          SpellKey = "spell.dispel_magic"
	SpellFear                 SpellKey = "spell.fear"
	SpellFireball             SpellKey = "spell.fireball"
	SpellFly                  SpellKey = "spell.fly"
	SpellGaseousForm          SpellKey = "spell.gaseous_form"
	SpellGlyphOfWarding       SpellKey = "spell.glyph_of_warding"
	SpellHaste                SpellKey = "spell.haste"
	SpellHypnoticPattern      SpellKey = "spell.hypnotic_pattern"
	SpellLightningBolt        SpellKey = "spell.lightning_bolt"
	SpellMagicCircle          SpellKey = "spell.magic_circle"
	SpellMajorImage           SpellKey = "spell.major_image"
	SpellMassHealingWord      SpellKey = "spell.mass_healing_word"
	SpellMeldIntoStone        SpellKey = "spell.meld_into_stone"
	SpellNondetection         SpellKey = "spell.nondetection"
	SpellPhantomSteed         SpellKey = "spell.phantom_steed"
	SpellPlantGrowth          SpellKey = "spell.plant_growth"
	SpellProtectionFromEnergy SpellKey = "spell.protection_from_energy"
	SpellRemoveCurse          SpellKey = "spell.remove_curse"
	SpellRevivify             SpellKey = "spell.revivify"
	SpellSending              SpellKey = "spell.sending"
	SpellSleetStorm           SpellKey = "spell.sleet_storm"
	SpellSlow                 SpellKey = "spell.slow"
	SpellSpeakWithDead        SpellKey = "spell.speak_with_dead"
	SpellSpeakWithPlants      SpellKey = "spell.speak_with_plants"
	SpellSpiritGuardians      SpellKey = "spell.spirit_guardians"
	SpellStinkingCloud        SpellKey = "spell.stinking_cloud"
	SpellTinyHut              SpellKey = "spell.tiny_hut"
	SpellTongues              SpellKey = "spell.tongues"
	SpellVampiricTouch        SpellKey = "spell.vampiric_touch"
	SpellWaterBreathing       SpellKey = "spell.water_breathing"
	SpellWaterWalk            SpellKey = "spell.water_walk"
	SpellWindWall             SpellKey = "spell.wind_wall"

	// Level 4
	SpellArcaneEye              SpellKey = "spell.arcane_eye"
	SpellAuraOfLife             SpellKey = "spell.aura_of_life"
	SpellBanishment             SpellKey = "spell.banishment"
	SpellBlackTentacles         SpellKey = "spell.black_tentacles"
	SpellBlight                 SpellKey = "spell.blight"
	SpellCharmMonster           SpellKey = "spell.charm_monster"
	SpellCompulsion             SpellKey = "spell.compulsion"
	SpellConfusion              SpellKey = "spell.confusion"
	SpellConjureMinorElementals SpellKey = "spell.conjure_minor_elementals"
	SpellConjureWoodlandBeings  SpellKey = "spell.conjure_woodland_beings"
	SpellControlWater           SpellKey = "spell.control_water"
	SpellDeathWard              SpellKey = "spell.death_ward"
	SpellDimensionDoor          SpellKey = "spell.dimension_door"
	SpellDivination             SpellKey = "spell.divination"
	SpellDominateBeast          SpellKey = "spell.dominate_beast"
	SpellFabricate              SpellKey = "spell.fabricate"
	SpellFaithfulHound          SpellKey = "spell.faithful_hound"
	SpellFireShield             SpellKey = "spell.fire_shield"
	SpellFreedomOfMovement      SpellKey = "spell.freedom_of_movement"
	SpellGiantInsect            SpellKey = "spell.giant_insect"
	SpellGreaterInvisibility    SpellKey = "spell.greater_invisibility"
	SpellGuardianOfFaith        SpellKey = "spell.guardian_of_faith"
	SpellHallucinatoryTerrain   SpellKey = "spell.hallucinatory_terrain"
	SpellIceStorm               SpellKey = "spell.ice_storm"
	SpellLocateCreature         SpellKey = "spell.locate_creature"
	SpellPhantasmalKiller       SpellKey = "spell.phantasmal_killer"
	SpellPolymorph              SpellKey = "spell.polymorph"
	SpellPrivateSanctum         SpellKey = "spell.private_sanctum"
	SpellResilientSphere        SpellKey = "spell.resilient_sphere"
	SpellSecretChest            SpellKey = "spell.secret_chest"
	SpellStoneShape             SpellKey = "spell.stone_shape"
	SpellStoneskin              SpellKey = "spell.stoneskin"
	SpellVitriolicSphere        SpellKey = "spell.vitriolic_sphere"
	SpellWallOfFire             SpellKey = "spell.wall_of_fire"

	// Level 5
	SpellAnimateObjects      SpellKey = "spell.animate_objects"
	SpellAntilifeShell       SpellKey = "spell.antilife_shell"
	SpellArcaneHand          SpellKey = "spell.arcane_hand"
	SpellAwaken              SpellKey = "spell.awaken"
	SpellCloudkill           SpellKey = "spell.cloudkill"
	SpellCommune             SpellKey = "spell.commune"
	SpellCommuneWithNature   SpellKey = "spell.commune_with_nature"
	SpellConeOfCold          SpellKey = "spell.cone_of_cold"
	SpellConjureElemental    SpellKey = "spell.conjure_elemental"
	SpellContactOtherPlane   SpellKey = "spell.contact_other_plane"
	SpellContagion           SpellKey = "spell.contagion"
	SpellCreation            SpellKey = "spell.creation"
	SpellDispelEvilAndGood   SpellKey = "spell.dispel_evil_and_good"
	SpellDominatePerson      SpellKey = "spell.dominate_person"
	SpellDream               SpellKey = "spell.dream"
	SpellFlameStrike         SpellKey = "spell.flame_strike"
	SpellGeas                SpellKey = "spell.geas"
	SpellGreaterRestoration  SpellKey = "spell.greater_restoration"
	SpellHallow              SpellKey = "spell.hallow"
	SpellHoldMonster         SpellKey = "spell.hold_monster"
	SpellInsectPlague        SpellKey = "spell.insect_plague"
	SpellLegendLore          SpellKey = "spell.legend_lore"
	SpellMassCureWounds      SpellKey = "spell.mass_cure_wounds"
	SpellMislead             SpellKey = "spell.mislead"
	SpellModifyMemory        SpellKey = "spell.modify_memory"
	SpellPasswall            SpellKey = "spell.passwall"
	SpellPlanarBinding       SpellKey = "spell.planar_binding"
	SpellRaiseDead           SpellKey = "spell.raise_dead"
	SpellReincarnate         SpellKey = "spell.reincarnate"
	SpellScrying             SpellKey = "spell.scrying"
	SpellSeeming             SpellKey = "spell.seeming"
	SpellSummonDragon        SpellKey = "spell.summon_dragon"
	SpellTelekinesis         SpellKey = "spell.telekinesis"
	SpellTelepathicBond      SpellKey = "spell.telepathic_bond"
	SpellTeleportationCircle SpellKey = "spell.teleportation_circle"
	SpellTreeStride          SpellKey = "spell.tree_stride"
	SpellWallOfForce         SpellKey = "spell.wall_of_force"
	SpellWallOfStone         SpellKey = "spell.wall_of_stone"

	// Level 6
	SpellBladeBarrier           SpellKey = "spell.blade_barrier"
	SpellChainLightning         SpellKey = "spell.chain_lightning"
	SpellCircleOfDeath          SpellKey = "spell.circle_of_death"
	SpellConjureFey             SpellKey = "spell.conjure_fey"
	SpellContingency            SpellKey = "spell.contingency"
	SpellCreateUndead           SpellKey = "spell.create_undead"
	SpellDisintegrate           SpellKey = "spell.disintegrate"
	SpellEyebite                SpellKey = "spell.eyebite"
	SpellFindThePath            SpellKey = "spell.find_the_path"
	SpellFleshToStone           SpellKey = "spell.flesh_to_stone"
	SpellForbiddance            SpellKey = "spell.forbiddance"
	SpellFreezingSphere         SpellKey = "spell.freezing_sphere"
	SpellGlobeOfInvulnerability SpellKey = "spell.globe_of_invulnerability"
	SpellGuardsAndWards         SpellKey = "spell.guards_and_wards"
	SpellHarm                   SpellKey = "spell.harm"
	SpellHeal                   SpellKey = "spell.heal"
	SpellHeroesFeast            SpellKey = "spell.heroes_feast"
	SpellInstantSummons         SpellKey = "spell.instant_summons"
	SpellIrresistibleDance      SpellKey = "spell.irresistible_dance"
	SpellMagicJar               SpellKey = "spell.magic_jar"
	SpellMassSuggestion         SpellKey = "spell.mass_suggestion"
	SpellMoveEarth              SpellKey = "spell.move_earth"
	SpellPlanarAlly             SpellKey = "spell.planar_ally"
	SpellProgrammedIllusion     SpellKey = "spell.programmed_illusion"
	SpellSunbeam                SpellKey = "spell.sunbeam"
	SpellTransportViaPlants     SpellKey = "spell.transport_via_plants"
	SpellTrueSeeing             SpellKey = "spell.true_seeing"
	SpellWallOfIce              SpellKey = "spell.wall_of_ice"
	SpellWallOfThorns           SpellKey = "spell.wall_of_thorns"
	SpellWindWalk               SpellKey = "spell.wind_walk"
	SpellWordOfRecall           SpellKey = "spell.word_of_recall"

	// Level 7
	SpellArcaneSword          SpellKey = "spell.arcane_sword"
	SpellConjureCelestial     SpellKey = "spell.conjure_celestial"
	SpellDelayedBlastFireball SpellKey = "spell.delayed_blast_fireball"
	SpellDivineWord           SpellKey = "spell.divine_word"
	SpellEtherealness         SpellKey = "spell.etherealness"
	SpellFingerOfDeath        SpellKey = "spell.finger_of_death"
	SpellFireStorm            SpellKey = "spell.fire_storm"
	SpellForcecage            SpellKey = "spell.forcecage"
	SpellMagnificentMansion   SpellKey = "spell.magnificent_mansion"
	SpellMirageArcane         SpellKey = "spell.mirage_arcane"
	SpellPlaneShift           SpellKey = "spell.plane_shift"
	SpellPrismaticSpray       SpellKey = "spell.prismatic_spray"
	SpellProjectImage         SpellKey = "spell.project_image"
	SpellRegenerate           SpellKey = "spell.regenerate"
	SpellResurrection         SpellKey = "spell.resurrection"
	SpellReverseGravity       SpellKey = "spell.reverse_gravity"
	SpellSequester            SpellKey = "spell.sequester"
	SpellSimulacrum           SpellKey = "spell.simulacrum"
	SpellSymbol               SpellKey = "spell.symbol"
	SpellTeleport             SpellKey = "spell.teleport"

	// Level 8
	SpellAnimalShapes      SpellKey = "spell.animal_shapes"
	SpellAntimagicField    SpellKey = "spell.antimagic_field"
	SpellAntipathySympathy SpellKey = "spell.antipathy_sympathy"
	SpellBefuddlement      SpellKey = "spell.befuddlement"
	SpellClone             SpellKey = "spell.clone"
	SpellControlWeather    SpellKey = "spell.control_weather"
	SpellDemiplane         SpellKey = "spell.demiplane"
	SpellDominateMonster   SpellKey = "spell.dominate_monster"
	SpellEarthquake        SpellKey = "spell.earthquake"
	SpellGlibness          SpellKey = "spell.glibness"
	SpellHolyAura          SpellKey = "spell.holy_aura"
	SpellIncendiaryCloud   SpellKey = "spell.incendiary_cloud"
	SpellMaze              SpellKey = "spell.maze"
	SpellMindBlank         SpellKey = "spell.mind_blank"
	SpellPowerWordStun     SpellKey = "spell.power_word_stun"
	SpellSunburst          SpellKey = "spell.sunburst"
	SpellTsunami           SpellKey = "spell.tsunami"

	// Level 9
	SpellAstralProjection SpellKey = "spell.astral_projection"
	SpellForesight        SpellKey = "spell.foresight"
	SpellGate             SpellKey = "spell.gate"
	SpellImprisonment     SpellKey = "spell.imprisonment"
	SpellMassHeal         SpellKey = "spell.mass_heal"
	SpellMeteorSwarm      SpellKey = "spell.meteor_swarm"
	SpellPowerWordHeal    SpellKey = "spell.power_word_heal"
	SpellPowerWordKill    SpellKey = "spell.power_word_kill"
	SpellPrismaticWall    SpellKey = "spell.prismatic_wall"
	SpellShapechange      SpellKey = "spell.shapechange"
	SpellStormOfVengeance SpellKey = "spell.storm_of_vengeance"
	SpellTimeStop         SpellKey = "spell.time_stop"
	SpellTruePolymorph    SpellKey = "spell.true_polymorph"
	SpellTrueResurrection SpellKey = "spell.true_resurrection"
	SpellWeird            SpellKey = "spell.weird"
	SpellWish             SpellKey = "spell.wish"
)

// SpellKeyFromString returns the declared spell key named s
func SpellKeyFromString(s string) (SpellKey, error) {
	switch value := SpellKey(s); value {
	case SpellAcidSplash,
		SpellChillTouch,
		SpellDancingLights,
		SpellDruidcraft,
		SpellEldritchBlast,
		SpellElementalism,
		SpellFireBolt,
		SpellGuidance,
		SpellLight,
		SpellMageHand,
		SpellMending,
		SpellMessage,
		SpellMinorIllusion,
		SpellPoisonSpray,
		SpellPrestidigitation,
		SpellProduceFlame,
		SpellRayOfFrost,
		SpellResistance,
		SpellSacredFlame,
		SpellShillelagh,
		SpellShockingGrasp,
		SpellSorcerousBurst,
		SpellSpareTheDying,
		SpellStarryWisp,
		SpellThaumaturgy,
		SpellTrueStrike,
		SpellViciousMockery,
		SpellAlarm,
		SpellAnimalFriendship,
		SpellBane,
		SpellBless,
		SpellBurningHands,
		SpellCharmPerson,
		SpellChromaticOrb,
		SpellColorSpray,
		SpellCommand,
		SpellComprehendLanguages,
		SpellCreateOrDestroyWater,
		SpellCureWounds,
		SpellDetectEvilAndGood,
		SpellDetectMagic,
		SpellDetectPoisonAndDisease,
		SpellDisguiseSelf,
		SpellDissonantWhispers,
		SpellDivineFavor,
		SpellDivineSmite,
		SpellEnsnaringStrike,
		SpellEntangle,
		SpellExpeditiousRetreat,
		SpellFaerieFire,
		SpellFalseLife,
		SpellFeatherFall,
		SpellFindFamiliar,
		SpellFloatingDisk,
		SpellFogCloud,
		SpellGoodberry,
		SpellGrease,
		SpellGuidingBolt,
		SpellHealingWord,
		SpellHellishRebuke,
		SpellHeroism,
		SpellHex,
		SpellHideousLaughter,
		SpellHuntersMark,
		SpellIceKnife,
		SpellIdentify,
		SpellIllusoryScript,
		SpellInflictWounds,
		SpellJump,
		SpellLongstrider,
		SpellMageArmor,
		SpellMagicMissile,
		SpellProtectionFromEvilAndGood,
		SpellPurifyFoodAndDrink,
		SpellRayOfSickness,
		SpellSanctuary,
		SpellSearingSmite,
		SpellShield,
		SpellShieldOfFaith,
		SpellSilentImage,
		SpellSleep,
		SpellSpeakWithAnimals,
		SpellThunderwave,
		SpellUnseenServant,
		SpellAcidArrow,
		SpellAid,
		SpellAlterSelf,
		SpellAnimalMessenger,
		SpellArcaneLock,
		SpellArcanistsMagicAura,
		SpellAugury,
		SpellBarkskin,
		SpellBlindnessDeafness,
		SpellBlur,
		SpellCalmEmotions,
		SpellContinualFlame,
		SpellDarkness,
		SpellDarkvision,
		SpellDetectThoughts,
		SpellDragonsBreath,
		SpellEnhanceAbility,
		SpellEnlargeReduce,
		SpellEnthrall,
		SpellFindSteed,
		SpellFindTraps,
		SpellFlameBlade,
		SpellFlamingSphere,
		SpellGentleRepose,
		SpellGustOfWind,
		SpellHeatMetal,
		SpellHoldPerson,
		SpellInvisibility,
		SpellKnock,
		SpellLesserRestoration,
		SpellLevitate,
		SpellLocateAnimalsOrPlants,
		SpellLocateObject,
		SpellMagicMouth,
		SpellMagicWeapon,
		SpellMindSpike,
		SpellMirrorImage,
		SpellMistyStep,
		SpellMoonbeam,
		SpellPassWithoutTrace,
		SpellPhantasmalForce,
		SpellPrayerOfHealing,
		SpellProtectionFromPoison,
		SpellRayOfEnfeeblement,
		SpellRopeTrick,
		SpellScorchingRay,
		SpellSeeInvisibility,
		SpellShatter,
		SpellShiningSmite,
		SpellSilence,
		SpellSpiderClimb,
		SpellSpikeGrowth,
		SpellSpiritualWeapon,
		SpellSuggestion,
		SpellWardingBond,
		SpellWeb,
		SpellAnimateDead,
		SpellBeaconOfHope,
		SpellBestowCurse,
		SpellBlink,
		SpellCallLightning,
		SpellClairvoyance,
		SpellConjureAnimals,
		SpellCounterspell,
		SpellCreateFoodAndWater,
		SpellDaylight,
		SpellDispelMagic,
		SpellFear,
		SpellFireball,
		SpellFly,
		SpellGaseousForm,
		SpellGlyphOfWarding,
		SpellHaste,
		SpellHypnoticPattern,
		SpellLightningBolt,
		SpellMagicCircle,
		SpellMajorImage,
		SpellMassHealingWord,
		SpellMeldIntoStone,
		SpellNondetection,
		SpellPhantomSteed,
		SpellPlantGrowth,
		SpellProtectionFromEnergy,
		SpellRemoveCurse,
		SpellRevivify,
		SpellSending,
		SpellSleetStorm,
		SpellSlow,
		SpellSpeakWithDead,
		SpellSpeakWithPlants,
		SpellSpiritGuardians,
		SpellStinkingCloud,
		SpellTinyHut,
		SpellTongues,
		SpellVampiricTouch,
		SpellWaterBreathing,
		SpellWaterWalk,
		SpellWindWall,
		SpellArcaneEye,
		SpellAuraOfLife,
		SpellBanishment,
		SpellBlackTentacles,
		SpellBlight,
		SpellCharmMonster,
		SpellCompulsion,
		SpellConfusion,
		SpellConjureMinorElementals,
		SpellConjureWoodlandBeings,
		SpellControlWater,
		SpellDeathWard,
		SpellDimensionDoor,
		SpellDivination,
		SpellDominateBeast,
		SpellFabricate,
		SpellFaithfulHound,
		SpellFireShield,
		SpellFreedomOfMovement,
		SpellGiantInsect,
		SpellGreaterInvisibility,
		SpellGuardianOfFaith,
		SpellHallucinatoryTerrain,
		SpellIceStorm,
		SpellLocateCreature,
		SpellPhantasmalKiller,
		SpellPolymorph,
		SpellPrivateSanctum,
		SpellResilientSphere,
		SpellSecretChest,
		SpellStoneShape,
		SpellStoneskin,
		SpellVitriolicSphere,
		SpellWallOfFire,
		SpellAnimateObjects,
		SpellAntilifeShell,
		SpellArcaneHand,
		SpellAwaken,
		SpellCloudkill,
		SpellCommune,
		SpellCommuneWithNature,
		SpellConeOfCold,
		SpellConjureElemental,
		SpellContactOtherPlane,
		SpellContagion,
		SpellCreation,
		SpellDispelEvilAndGood,
		SpellDominatePerson,
		SpellDream,
		SpellFlameStrike,
		SpellGeas,
		SpellGreaterRestoration,
		SpellHallow,
		SpellHoldMonster,
		SpellInsectPlague,
		SpellLegendLore,
		SpellMassCureWounds,
		SpellMislead,
		SpellModifyMemory,
		SpellPasswall,
		SpellPlanarBinding,
		SpellRaiseDead,
		SpellReincarnate,
		SpellScrying,
		SpellSeeming,
		SpellSummonDragon,
		SpellTelekinesis,
		SpellTelepathicBond,
		SpellTeleportationCircle,
		SpellTreeStride,
		SpellWallOfForce,
		SpellWallOfStone,
		SpellBladeBarrier,
		SpellChainLightning,
		SpellCircleOfDeath,
		SpellConjureFey,
		SpellContingency,
		SpellCreateUndead,
		SpellDisintegrate,
		SpellEyebite,
		SpellFindThePath,
		SpellFleshToStone,
		SpellForbiddance,
		SpellFreezingSphere,
		SpellGlobeOfInvulnerability,
		SpellGuardsAndWards,
		SpellHarm,
		SpellHeal,
		SpellHeroesFeast,
		SpellInstantSummons,
		SpellIrresistibleDance,
		SpellMagicJar,
		SpellMassSuggestion,
		SpellMoveEarth,
		SpellPlanarAlly,
		SpellProgrammedIllusion,
		SpellSunbeam,
		SpellTransportViaPlants,
		SpellTrueSeeing,
		SpellWallOfIce,
		SpellWallOfThorns,
		SpellWindWalk,
		SpellWordOfRecall,
		SpellArcaneSword,
		SpellConjureCelestial,
		SpellDelayedBlastFireball,
		SpellDivineWord,
		SpellEtherealness,
		SpellFingerOfDeath,
		SpellFireStorm,
		SpellForcecage,
		SpellMagnificentMansion,
		SpellMirageArcane,
		SpellPlaneShift,
		SpellPrismaticSpray,
		SpellProjectImage,
		SpellRegenerate,
		SpellResurrection,
		SpellReverseGravity,
		SpellSequester,
		SpellSimulacrum,
		SpellSymbol,
		SpellTeleport,
		SpellAnimalShapes,
		SpellAntimagicField,
		SpellAntipathySympathy,
		SpellBefuddlement,
		SpellClone,
		SpellControlWeather,
		SpellDemiplane,
		SpellDominateMonster,
		SpellEarthquake,
		SpellGlibness,
		SpellHolyAura,
		SpellIncendiaryCloud,
		SpellMaze,
		SpellMindBlank,
		SpellPowerWordStun,
		SpellSunburst,
		SpellTsunami,
		SpellAstralProjection,
		SpellForesight,
		SpellGate,
		SpellImprisonment,
		SpellMassHeal,
		SpellMeteorSwarm,
		SpellPowerWordHeal,
		SpellPowerWordKill,
		SpellPrismaticWall,
		SpellShapechange,
		SpellStormOfVengeance,
		SpellTimeStop,
		SpellTruePolymorph,
		SpellTrueResurrection,
		SpellWeird,
		SpellWish:
		return value, nil
	default:
		return "", fmt.Errorf("unknown spell key %q", s)
	}
}
