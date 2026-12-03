package save_test

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/dbd/ShellQuest/internal/adapters/save"
	"github.com/dbd/ShellQuest/internal/domain/controller"
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/game"
	"github.com/dbd/ShellQuest/internal/rand"
	"github.com/dbd/ShellQuest/internal/savedata"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
	"github.com/dbd/ShellQuest/internal/testutil/fixtures"
	TestWorld "github.com/dbd/ShellQuest/internal/testutil/world"
	"github.com/dbd/ShellQuest/internal/trace"
)

// testPlayer is a player controller whose callbacks do nothing.
func testPlayer(id types.ActorID) *controller.PlayerController {
	return controller.NewPlayer(id, func(*types.PromptCtx) {}, func([]types.FeatureOption) {}, func([]types.FeatureOption) {})
}

func setupCombatGame(t *testing.T) (*game.Game, *state.State, *state.Factory) {
	t.Helper()
	fac, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}
	s, err := fac.NewState(state.StateConfig{World: TestWorld.NewDungeon()})
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	seed := rand.NewUInt64()
	g := game.NewGame(game.Config{RNG: rand.NewSeeded(seed), Seed: seed, Sink: trace.NopSink{}}, s)

	ba, err := fac.NewActor(map[string]any{"name": "Alice", "hp": 20, "maxHp": 20, "baseMoveSpeed": types.DistanceFeet(30)})
	if err != nil {
		t.Fatalf("NewActor Alice: %v", err)
	}
	if err := s.AddActor(ba); err != nil {
		t.Fatalf("AddActor Alice: %v", err)
	}
	if err := s.World.PlaceActor(ba.ID(), types.Pos{X: 1, Y: 1}); err != nil {
		t.Fatalf("PlaceActor Alice: %v", err)
	}
	g.AddController(ba.ID(), testPlayer(ba.ID()))

	ga, err := fac.NewActor(map[string]any{"name": "Bob", "hp": 20, "maxHp": 20, "baseMoveSpeed": types.DistanceFeet(30)})
	if err != nil {
		t.Fatalf("NewActor Bob: %v", err)
	}
	if err := s.AddActor(ga); err != nil {
		t.Fatalf("AddActor Bob: %v", err)
	}
	if err := s.World.PlaceActor(ga.ID(), types.Pos{X: 3, Y: 3}); err != nil {
		t.Fatalf("PlaceActor Bob: %v", err)
	}
	g.AddController(ga.ID(), controller.NewAI(ga.ID()))

	g.StartCombat([]types.ActorID{ga.ID(), ba.ID()})
	g.SetPlayerIDs([]types.ActorID{ba.ID()})

	return g, s, fac
}

func TestLoadRoundtrip_Snapshot(t *testing.T) {
	g, s, _ := setupCombatGame(t)

	// capture state before save
	snapBefore := g.Snapshot()
	if len(snapBefore.Combat.Order) == 0 {
		t.Fatal("no combat order before save")
	}

	// save
	gameParams := types.FlattenParams(g.ToParams())
	a, fi, ci, sp, ii, ar := types.CurrentIDCounters()
	counters := savedata.IDCounters{
		Actor: a, FeatureInstance: fi, ClassInstance: ci,
		Spell: sp, ItemInstance: ii, Area: ar,
	}
	path := filepath.Join(t.TempDir(), "save.json")
	if err := save.SaveState(s.Actors, s.World, s.WorldSpec, gameParams, counters, path); err != nil {
		t.Fatalf("SaveState: %v", err)
	}

	// load
	sf, err := save.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	fac2, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory2: %v", err)
	}
	s2, gameParams2, err := save.Reconstruct(sf, fac2)
	if err != nil {
		t.Fatalf("Reconstruct: %v", err)
	}

	var seed uint64
	switch v := gameParams2["rng_seed"].(type) {
	case uint64:
		seed = v
	case float64:
		seed = uint64(v)
	}
	g2 := game.NewGame(game.Config{RNG: rand.NewSeeded(seed), Seed: seed, Params: gameParams2}, s2)

	playerIDs := g2.PlayerIDs()
	if len(playerIDs) == 0 {
		t.Error("player IDs not restored after load")
	}
	playerSet := make(map[types.ActorID]bool)
	for _, id := range playerIDs {
		playerSet[id] = true
	}
	for id := range s2.Actors {
		if playerSet[id] {
			g2.AddController(id, testPlayer(id))
		} else {
			g2.AddController(id, controller.NewAI(id))
		}
	}

	snapAfter := g2.Snapshot()

	if snapAfter.Mode != snapBefore.Mode {
		t.Errorf("mode mismatch: before=%v after=%v", snapBefore.Mode, snapAfter.Mode)
	}
	if len(snapAfter.Combat.Order) != len(snapBefore.Combat.Order) {
		t.Errorf("combat order length mismatch: before=%d after=%d",
			len(snapBefore.Combat.Order), len(snapAfter.Combat.Order))
	}
	if snapAfter.Combat.Round != snapBefore.Combat.Round {
		t.Errorf("round mismatch: before=%d after=%d", snapBefore.Combat.Round, snapAfter.Combat.Round)
	}
}

func TestSaveLoadPreservesRNG(t *testing.T) {
	s, _ := newSavedActor(t, map[string]any{"hp": 10, "maxHp": 10})
	const seed = uint64(12345)
	rng := rand.NewSeeded(seed)
	g := game.NewGame(game.Config{RNG: rng, Seed: seed}, s)
	for range 7 {
		rng.Roll(20)
	}

	path := filepath.Join(t.TempDir(), "save.json")
	if err := save.SaveState(s.Actors, s.World, s.WorldSpec, types.FlattenParams(g.ToParams()), savedata.IDCounters{}, path); err != nil {
		t.Fatalf("SaveState: %v", err)
	}
	sf, err := save.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	fac, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}
	s2, gameParams, err := save.Reconstruct(sf, fac)
	if err != nil {
		t.Fatalf("Reconstruct: %v", err)
	}
	rng2 := rand.NewSeeded(seed)
	game.NewGame(game.Config{RNG: rng2, Seed: seed, Params: gameParams}, s2)

	for i := range 10 {
		if want, got := rng.Roll(20), rng2.Roll(20); want != got {
			t.Fatalf("roll %d after load: want %d, got %d", i, want, got)
		}
	}
}

// newSavedActor creates an actor through a fresh factory and adds it to a new state.
func newSavedActor(t *testing.T, params map[string]any) (*state.State, *state.Actor) {
	t.Helper()
	fac, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}
	s, err := fac.NewState(state.StateConfig{World: TestWorld.NewDungeon()})
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	a, err := fac.NewActor(params)
	if err != nil {
		t.Fatalf("NewActor: %v", err)
	}
	if err := s.AddActor(a); err != nil {
		t.Fatalf("AddActor: %v", err)
	}
	return s, a
}

// roundTrip saves the state to disk, loads it, and returns the restored actor.
func roundTrip(t *testing.T, s *state.State, id types.ActorID) *state.Actor {
	t.Helper()
	path := filepath.Join(t.TempDir(), "save.json")
	if err := save.SaveState(s.Actors, s.World, s.WorldSpec, map[string]any{}, savedata.IDCounters{}, path); err != nil {
		t.Fatalf("SaveState: %v", err)
	}
	sf, err := save.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	fac, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}
	s2, _, err := save.Reconstruct(sf, fac)
	if err != nil {
		t.Fatalf("Reconstruct: %v", err)
	}
	a, ok := s2.Actor(id)
	if !ok {
		t.Fatalf("actor %d not restored", id)
	}
	return a
}

func featuresOfType(a *state.Actor, key types.FeatureKey) []feature.Feature {
	var out []feature.Feature
	for _, f := range a.Features() {
		if f.Type() == key {
			out = append(out, f)
		}
	}
	return out
}

func TestRestoreDoesNotRerunGrants(t *testing.T) {
	s, a := newSavedActor(t, map[string]any{
		"hp": 10, "maxHp": 10,
		"species": string(types.SpeciesHuman),
		"classes": map[types.ClassKey]types.ClassProgress{
			types.ClassFighter: {Class: types.ClassFighter, Level: 1},
		},
	})
	a.GetResource(types.ResourceSecondWind).Used = 1

	savedIDs := map[types.FeatureInstanceID]types.FeatureKey{}
	for _, f := range a.Features() {
		if f.Type() != types.FeatureWeapon && f.Type() != types.FeatureArmor {
			savedIDs[f.ID()] = f.Type()
		}
	}

	r := roundTrip(t, s, a.ID())

	restoredIDs := map[types.FeatureInstanceID]types.FeatureKey{}
	for _, f := range r.Features() {
		if f.Type() != types.FeatureWeapon && f.Type() != types.FeatureArmor {
			restoredIDs[f.ID()] = f.Type()
		}
	}
	if len(restoredIDs) != len(savedIDs) {
		t.Errorf("feature count: want %d, got %d", len(savedIDs), len(restoredIDs))
	}
	for id, key := range savedIDs {
		if restoredIDs[id] != key {
			t.Errorf("feature %d: want %v, got %v", id, key, restoredIDs[id])
		}
	}
	if got := r.GetResource(types.ResourceSecondWind).Used; got != 1 {
		t.Errorf("Second Wind Used: want 1, got %d", got)
	}
	if n := len(featuresOfType(r, types.FeatureResourceful)); n != 1 {
		t.Errorf("Resourceful: want 1, got %d", n)
	}

	weapons := featuresOfType(r, types.FeatureWeapon)
	if len(weapons) != 1 {
		t.Fatalf("weapon features: want 1, got %d", len(weapons))
	}
	eq, ok := r.EquippedWeapon().(items.Equipable)
	if !ok {
		t.Fatal("equipped weapon is not Equipable")
	}
	if g := eq.GrantedFeature(); g == nil || *g != weapons[0].ID() {
		t.Errorf("granted feature: want %d, got %v", weapons[0].ID(), g)
	}
}

// TestRestoreKeepsRageExtension saves mid-rage with the extension earned and
// unearned. The restored Raging keeps its ID and gives the same end-of-turn
// Dispel result as before the save: kept when extended, ended when not.
func TestRestoreKeepsRageExtension(t *testing.T) {
	cases := []struct {
		name       string
		attacked   bool
		wantDispel bool
	}{
		{"extended", true, false},
		{"not extended", false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, a := newSavedActor(t, map[string]any{
				"hp": 20, "maxHp": 20,
				"classes": map[types.ClassKey]types.ClassProgress{
					types.ClassBarbarian: {Class: types.ClassBarbarian, Level: 1},
				},
			})
			evts := []events.Event{
				events.ApplyEffect{
					TargetID:      a.ID(),
					SourceActorID: a.ID(),
					EffectType:    types.EffectRaging,
					ClassKey:      types.ClassBarbarian,
					Duration:      types.DurationIndefinite,
				},
				events.TurnStarted{ActorID: a.ID(), TurnNumber: 2},
			}
			if tc.attacked {
				evts = append(evts, events.Attack{AttackerID: a.ID()})
			}
			for _, e := range evts {
				s.Reduce(state.ReduceCtx{Sink: s.Sink}, e)
			}

			ragingBefore := featuresOfType(a, types.FeatureRaging)
			if len(ragingBefore) != 1 {
				t.Fatalf("Raging before save: want 1, got %d", len(ragingBefore))
			}
			before := ragingBefore[0].(hooks.Dispel).Dispel(&hooks.TurnCtx{})

			r := roundTrip(t, s, a.ID())

			if !r.HasEffect(types.EffectRaging) {
				t.Fatal("EffectRaging not restored")
			}
			ragingAfter := featuresOfType(r, types.FeatureRaging)
			if len(ragingAfter) != 1 {
				t.Fatalf("Raging after load: want 1, got %d", len(ragingAfter))
			}
			if ragingAfter[0].ID() != ragingBefore[0].ID() {
				t.Errorf("Raging ID: want %d, got %d", ragingBefore[0].ID(), ragingAfter[0].ID())
			}
			after := ragingAfter[0].(hooks.Dispel).Dispel(&hooks.TurnCtx{})

			if after != before {
				t.Errorf("Dispel after load = %+v, before save = %+v", after, before)
			}
			if got := after.FeatureInstanceID != types.InvalidFeatureInstanceID; got != tc.wantDispel {
				t.Errorf("dispel = %v, want %v", got, tc.wantDispel)
			}
		})
	}
}

func TestRestoreKeepsSpentActionSurge(t *testing.T) {
	s, a := newSavedActor(t, map[string]any{
		"hp": 10, "maxHp": 10,
		"classes": map[types.ClassKey]types.ClassProgress{
			types.ClassFighter: {Class: types.ClassFighter, Level: 2},
		},
	})
	a.GetResource(types.ResourceActionSurge).Used = 1

	r := roundTrip(t, s, a.ID())

	res := r.GetResource(types.ResourceActionSurge)
	if res == nil {
		t.Fatal("ResourceActionSurge not restored")
	}
	if res.Used != 1 || res.Uses != 1 {
		t.Errorf("Action Surge: want Used=1 Uses=1, got Used=%d Uses=%d", res.Used, res.Uses)
	}
}

func TestRestoreKeepsEmptyWeaponSlot(t *testing.T) {
	s, a := newSavedActor(t, map[string]any{"hp": 10, "maxHp": 10})
	s.Reduce(state.ReduceCtx{Sink: s.Sink}, events.UnequipItem{TargetID: a.ID(), Item: a.EquippedWeapon()})
	if a.EquippedWeapon() != nil {
		t.Fatal("weapon still equipped before save")
	}

	r := roundTrip(t, s, a.ID())

	if w := r.EquippedWeapon(); w != nil {
		t.Errorf("weapon slot: want empty, got %v", w.Key())
	}
	if n := len(featuresOfType(r, types.FeatureWeapon)); n != 0 {
		t.Errorf("weapon features: want 0, got %d", n)
	}
	if r.Inventory().GetKey(types.ItemKeyWeaponUnarmedStrike) == nil {
		t.Error("Unarmed Strike missing from inventory")
	}
}

func TestRestoreKeepsStatelessFeatures(t *testing.T) {
	s, a := newSavedActor(t, map[string]any{
		"hp": 10, "maxHp": 10,
		"classes": map[types.ClassKey]types.ClassProgress{
			types.ClassBarbarian: {Class: types.ClassBarbarian, Level: 1},
		},
	})
	before := featuresOfType(a, types.FeatureUnarmoredDefense)
	if len(before) != 1 {
		t.Fatalf("UnarmoredDefense before save: want 1, got %d", len(before))
	}

	r := roundTrip(t, s, a.ID())

	after := featuresOfType(r, types.FeatureUnarmoredDefense)
	if len(after) != 1 {
		t.Fatalf("UnarmoredDefense after restore: want 1, got %d", len(after))
	}
	if after[0].ID() != before[0].ID() {
		t.Errorf("ID: want %d, got %d", before[0].ID(), after[0].ID())
	}
	ck, ok := after[0].(interface{ ClassKey() types.ClassKey })
	if !ok || ck.ClassKey() != types.ClassBarbarian {
		t.Errorf("ClassKey: want %v", types.ClassBarbarian)
	}
	wantAC := hooks.Of[hooks.ModifyAC](a.Hooks())
	gotAC := hooks.Of[hooks.ModifyAC](r.Hooks())
	if len(gotAC) != len(wantAC) {
		t.Errorf("ModifyAC hooks: want %d, got %d", len(wantAC), len(gotAC))
	}
}

func grantedTags() types.Tags {
	return types.Tags{
		types.SkillStealth:          true,
		types.SavingThrowStrength:   true,
		types.ToolThievesTools:      true,
		types.ArmorCategoryHeavy:    true,
		types.WeaponCategoryMartial: true,
		types.DamageThunder:         true,
		types.WeaponMasteryTopple:   true,
		types.ItemWeapon:            true,
		types.WeaponFinesse:         true,
		types.AttackMelee:           true,
	}
}

func newGrantedProficiencyActor(t *testing.T) (*state.State, *state.Actor) {
	t.Helper()
	return newSavedActor(t, map[string]any{
		"hp": 10, "maxHp": 10,
		"effects": []types.Effect{{
			Type:               types.EffectGrantedProficiency,
			Duration:           types.DurationIndefinite,
			GrantedProficiency: grantedTags(),
		}},
	})
}

func TestRestoreKeepsGrantedProficiencyTags(t *testing.T) {
	s, a := newGrantedProficiencyActor(t)

	r := roundTrip(t, s, a.ID())

	var got types.Tags
	for _, e := range r.Effects() {
		if e.Type == types.EffectGrantedProficiency {
			got = e.GrantedProficiency
		}
	}
	want := grantedTags()
	if len(got) != len(want) {
		t.Fatalf("granted tags: want %d, got %d (%v)", len(want), len(got), got)
	}
	for tag := range want {
		if !got.Has(tag) {
			t.Errorf("granted tag %v missing after load", tag)
		}
	}
}

// reconstructEdited saves s, replaces old with replacement in the saved file
// and returns Reconstruct's error.
// reconstructEdited saves s, replaces each old text with the replacement that
// follows it in edits, and returns what Reconstruct makes of the result.
func reconstructEdited(t *testing.T, s *state.State, edits ...string) error {
	t.Helper()
	path := filepath.Join(t.TempDir(), "save.json")
	if err := save.SaveState(s.Actors, s.World, s.WorldSpec, map[string]any{}, savedata.IDCounters{}, path); err != nil {
		t.Fatalf("SaveState: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(edits); i += 2 {
		old, replacement := edits[i], edits[i+1]
		if !bytes.Contains(data, []byte(old)) {
			t.Fatalf("saved file does not contain %s", old)
		}
		data = bytes.ReplaceAll(data, []byte(old), []byte(replacement))
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
	sf, err := save.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	fac, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}
	_, _, err = save.Reconstruct(sf, fac)
	return err
}

// newWizardWithDagger is a level 1 wizard who knows Fire Bolt and Shield and
// carries a dagger.
func newWizardWithDagger(t *testing.T) *state.State {
	t.Helper()
	s, _ := newSavedActor(t, map[string]any{
		"hp":    10,
		"maxHp": 10,
		"classes": map[types.ClassKey]types.ClassProgress{
			types.ClassWizard: {
				Class:       types.ClassWizard,
				Level:       1,
				KnownSpells: []types.SpellKey{types.SpellFireBolt, types.SpellShield},
			},
		},
		"inventory": []types.ItemSpec{{Key: types.ItemKeyWeaponDagger}},
	})
	return s
}

// TestReconstruct_ReportsEveryMissingReference: a save whose class, spell and
// item are all absent from the loaded content names all three, and fails
// before the ID counters are restored.
func TestReconstruct_ReportsEveryMissingReference(t *testing.T) {
	s := newWizardWithDagger(t)
	before, _, _, _, _, _ := types.CurrentIDCounters()

	err := reconstructEdited(t, s,
		`"class.wizard"`, `"class.bard"`,
		`"spell.shield"`, `"spell.wish"`,
		`"item.weapon.dagger"`, `"item.weapon.whip"`,
	)
	if err == nil {
		t.Fatal("Reconstruct with missing references: want error, got nil")
	}
	for _, want := range []string{
		`class "class.bard"`, `spell "spell.wish"`, `item "item.weapon.whip"`, "--content-dir",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("expected error containing %q, got:\n%v", want, err)
		}
	}
	if after, _, _, _, _, _ := types.CurrentIDCounters(); after != before {
		t.Errorf("actor ID counter: want %d untouched, got %d", before, after)
	}
}

// TestReconstruct_SavedTemplateOfAnotherKindIsError: a saved dagger whose
// template says armor neither fits its own weapon spec nor the loaded dagger.
func TestReconstruct_SavedTemplateOfAnotherKindIsError(t *testing.T) {
	s := newWizardWithDagger(t)
	err := reconstructEdited(t, s, `"tag.item.category.weapon"`, `"tag.item.category.armor"`)
	if err == nil {
		t.Fatal("Reconstruct with a mismatched template: want error, got nil")
	}
	for _, want := range []string{
		`item "item.weapon.dagger": saved template: field Weapon`,
		`item "item.weapon.dagger": saved as "tag.item.category.armor", loaded as "tag.item.category.weapon"`,
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("expected error containing %q, got:\n%v", want, err)
		}
	}
}

func TestReconstruct_UnknownTagIsError(t *testing.T) {
	s, _ := newGrantedProficiencyActor(t)
	if err := reconstructEdited(t, s, `"tag.skill.stealth"`, `"tag.skill.bogus"`); err == nil {
		t.Error("Reconstruct with an unknown tag: want error, got nil")
	}
}

// TestRestoreKeepsGroups: actors keep their groups, so a goblin is still
// hostile to an adventurer after load. Without them nothing is an enemy and
// combat ends as soon as it is checked.
func TestRestoreKeepsGroups(t *testing.T) {
	s, goblin := newSavedActor(t, map[string]any{"hp": 10, "maxHp": 10, "groups": []types.GroupKey{types.GroupKeyGoblin}})
	fac, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}
	adventurer, err := fac.NewActor(map[string]any{"hp": 10, "maxHp": 10, "groups": []types.GroupKey{types.GroupKeyAdventurer}})
	if err != nil {
		t.Fatalf("NewActor: %v", err)
	}
	if err := s.AddActor(adventurer); err != nil {
		t.Fatalf("AddActor: %v", err)
	}
	if !rules.IsHostile(goblin, adventurer) {
		t.Fatal("goblin not hostile to adventurer before save")
	}

	g := roundTrip(t, s, goblin.ID())
	a := roundTrip(t, s, adventurer.ID())

	for _, c := range []struct {
		actor *state.Actor
		want  types.GroupKey
	}{{g, types.GroupKeyGoblin}, {a, types.GroupKeyAdventurer}} {
		if gs := c.actor.Groups(); len(gs) != 1 || gs[0].Key() != c.want {
			t.Errorf("%s groups after load = %v, want [%s]", c.actor.Name(), gs, c.want)
		}
	}
	if !rules.IsHostile(g, a) {
		t.Error("goblin not hostile to adventurer after load")
	}
}

func TestReconstruct_UnknownGroupIsError(t *testing.T) {
	s, _ := newSavedActor(t, map[string]any{"hp": 10, "maxHp": 10, "groups": []types.GroupKey{types.GroupKeyGoblin}})
	if err := reconstructEdited(t, s, `"`+string(types.GroupKeyGoblin)+`"`, `"group.bogus"`); err == nil {
		t.Error("Reconstruct with an unknown group: want error, got nil")
	}
}

// TestRestoreKeepsArmorInInventory: armor in the inventory comes back with the
// template it was saved with, so homebrew armor that differs from its
// registered template keeps its own AC and tags.
func TestRestoreKeepsArmorInInventory(t *testing.T) {
	homebrew := fixtures.TemplatePlate()
	homebrew.Armor.AC = 19
	homebrew.Armor.Tags = types.Tags{types.ArmorCategoryHeavy: true, types.DamageCold: true}

	cases := []struct {
		name string
		tmpl *types.ItemTemplate
	}{
		{"registered", fixtures.TemplatePlate()},
		{"homebrew", homebrew},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			plate, err := items.NewArmor(*tc.tmpl)
			if err != nil {
				t.Fatalf("NewArmor: %v", err)
			}
			fac, err := state.NewFactory(nil, nil, nil)
			if err != nil {
				t.Fatalf("NewFactory: %v", err)
			}
			s, err := fac.NewState(state.StateConfig{World: TestWorld.NewDungeon()})
			if err != nil {
				t.Fatalf("NewState: %v", err)
			}
			a, err := dummies.Actor().HP(10).Inventory(plate).Build(fac)
			if err != nil {
				t.Fatalf("Build: %v", err)
			}
			if err := s.AddActor(a); err != nil {
				t.Fatalf("AddActor: %v", err)
			}

			r := roundTrip(t, s, a.ID())

			got, ok := items.AsArmor(r.Inventory().GetItem(plate.ID()))
			if !ok {
				t.Fatal("armor missing from inventory after load")
			}
			if got.Category() != tc.tmpl.Armor.Category {
				t.Errorf("category: want %v, got %v", tc.tmpl.Armor.Category, got.Category())
			}
			if got.AC() != tc.tmpl.Armor.AC {
				t.Errorf("AC: want %d, got %d", tc.tmpl.Armor.AC, got.AC())
			}
			if len(got.Tags()) != len(tc.tmpl.Armor.Tags) {
				t.Errorf("tags: want %v, got %v", tc.tmpl.Armor.Tags, got.Tags())
			}
			for tag := range tc.tmpl.Armor.Tags {
				if !got.Tags().Has(tag) {
					t.Errorf("tag %v missing after load", tag)
				}
			}
		})
	}
}

// TestRestoreKeepsEquippedWeapon: an equipped weapon comes back with the
// template it was saved with, so a homebrew weapon keeps its own damage and
// tags, and is still equipped with its weapon feature.
func TestRestoreKeepsEquippedWeapon(t *testing.T) {
	homebrew := fixtures.TemplateLongsword()
	homebrew.Weapon.DamageDice = dice.Dice{dice.D12}
	homebrew.Weapon.Tags.Add(types.DamageCold)

	cases := []struct {
		name string
		tmpl *types.ItemTemplate
	}{
		{"registered", fixtures.TemplateLongsword()},
		{"homebrew", homebrew},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sword, err := items.NewWeapon(*tc.tmpl)
			if err != nil {
				t.Fatalf("NewWeapon: %v", err)
			}
			fac, err := state.NewFactory(nil, nil, nil)
			if err != nil {
				t.Fatalf("NewFactory: %v", err)
			}
			s, err := fac.NewState(state.StateConfig{World: TestWorld.NewDungeon()})
			if err != nil {
				t.Fatalf("NewState: %v", err)
			}
			a, err := dummies.Actor().HP(10).Inventory(sword).Build(fac)
			if err != nil {
				t.Fatalf("Build: %v", err)
			}
			if err := s.AddActor(a); err != nil {
				t.Fatalf("AddActor: %v", err)
			}
			s.Reduce(state.ReduceCtx{Sink: s.Sink}, events.EquipItem{TargetID: a.ID(), Item: sword})
			if w := a.EquippedWeapon(); w == nil || w.ID() != sword.ID() {
				t.Fatal("sword not equipped before save")
			}

			r := roundTrip(t, s, a.ID())

			got, ok := items.AsWeapon(r.EquippedWeapon())
			if !ok || got.ID() != sword.ID() {
				t.Fatal("sword not equipped after load")
			}
			if !slices.Equal(got.RollDamage(), tc.tmpl.Weapon.DamageDice) {
				t.Errorf("damage dice: want %v, got %v", tc.tmpl.Weapon.DamageDice, got.RollDamage())
			}
			if len(got.Tags()) != len(tc.tmpl.Weapon.Tags) {
				t.Errorf("tags: want %v, got %v", tc.tmpl.Weapon.Tags, got.Tags())
			}
			for tag := range tc.tmpl.Weapon.Tags {
				if !got.Tags().Has(tag) {
					t.Errorf("tag %v missing after load", tag)
				}
			}
			weapons := featuresOfType(r, types.FeatureWeapon)
			if len(weapons) != 1 {
				t.Fatalf("weapon features: want 1, got %d", len(weapons))
			}
			eq, ok := r.EquippedWeapon().(items.Equipable)
			if !ok {
				t.Fatal("equipped weapon is not Equipable")
			}
			if g := eq.GrantedFeature(); g == nil || *g != weapons[0].ID() {
				t.Errorf("granted feature: want %d, got %v", weapons[0].ID(), g)
			}
		})
	}
}

func TestLegacySpellReactionsCollapseOnRestore(t *testing.T) {
	g, s, fac := setupCombatGame(t)
	path := filepath.Join(t.TempDir(), "legacy.json")
	a, fi, ci, sp, ii, ar := types.CurrentIDCounters()
	counters := savedata.IDCounters{Actor: a, FeatureInstance: fi, ClassInstance: ci, Spell: sp, ItemInstance: ii, Area: ar}
	if err := save.SaveState(s.Actors, s.World, s.WorldSpec, types.FlattenParams(g.ToParams()), counters, path); err != nil {
		t.Fatal(err)
	}
	sf, err := save.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if sf.Version != 1 {
		t.Fatalf("version changed: %d", sf.Version)
	}
	entry := &sf.Actors[0]
	id := types.ActorID(entry.ID)
	feats := entry.Params["features"].([]any)
	var retained types.FeatureInstanceID
	for _, raw := range feats {
		spec := raw.(map[string]any)
		if spec["Type"] == string(types.FeatureSpellReaction) {
			retained = types.FeatureInstanceID(spec["ID"].(float64))
			spec["Params"].(map[string]any)["spell"] = string(types.SpellShield)
		}
	}
	if retained == 0 {
		t.Fatal("missing spell-reaction feature")
	}
	// A legacy instance can refer to an unavailable, unprepared spell. It must
	// not become a catalog dependency or allocate an instance during restore.
	entry.Params["features"] = append(feats, map[string]any{
		"Type": string(types.FeatureSpellReaction), "ID": float64(retained + 10000),
		"Params": map[string]any{"spell": "test.deleted_reaction"},
	})
	restored, _, err := save.Reconstruct(sf, fac)
	if err != nil {
		t.Fatal(err)
	}
	check := func(actor *state.Actor) {
		t.Helper()
		count := 0
		for _, spec := range actor.ToParams()["features"].Get().([]feature.FeatureSpec) {
			if spec.Type != types.FeatureSpellReaction {
				continue
			}
			count++
			if spec.ID != retained {
				t.Errorf("retained ID = %d, want %d", spec.ID, retained)
			}
			if _, ok := spec.Params["spell"]; ok {
				t.Error("generic feature still saves spell key")
			}
		}
		if count != 1 {
			t.Errorf("got %d spell-reaction features", count)
		}
	}
	check(restored.Actors[id])
	check(roundTrip(t, restored, id))
}
