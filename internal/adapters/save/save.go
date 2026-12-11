package save

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/area"
	"github.com/dbd/ShellQuest/internal/domain/effect"
	"github.com/dbd/ShellQuest/internal/domain/faction"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	pcg_area "github.com/dbd/ShellQuest/internal/domain/procedural/area"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
	"github.com/dbd/ShellQuest/internal/savedata"
)

// Save marshals sf to JSON at path, creating the directory if needed.
func Save(sf savedata.SaveFile, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("failed to create save directory: %w", err)
	}
	data, err := json.MarshalIndent(sf, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal save file: %w", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write save file: %w", err)
	}
	return nil
}

// Load reads and unmarshals the save file at path. Returns an error on version mismatch.
func Load(path string) (savedata.SaveFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return savedata.SaveFile{}, fmt.Errorf("failed to read save file: %w", err)
	}
	var sf savedata.SaveFile
	if err := json.Unmarshal(data, &sf); err != nil {
		return savedata.SaveFile{}, fmt.Errorf("failed to unmarshal save file: %w", err)
	}
	if sf.Version != savedata.CurrentVersion {
		return savedata.SaveFile{}, fmt.Errorf("save version mismatch: got %d, want %d", sf.Version, savedata.CurrentVersion)
	}
	return sf, nil
}

// SaveState builds and writes a SaveFile from the live game state.
// Callers pass actors, area, areaSpec, pre-flattened game params, and ID counters.
// All ActorEntry construction is handled internally.
func SaveState(
	actors map[types.ActorID]*state.Actor,
	ar *area.Area,
	areaSpec types.AreaGenerationSpec,
	gameParams map[string]any,
	counters savedata.IDCounters,
	path string,
) error {
	entries := make([]savedata.ActorEntry, 0, len(actors))
	for _, actor := range actors {
		entries = append(entries, actorToEntry(actor))
	}
	sf := savedata.SaveFile{
		Version:    savedata.CurrentVersion,
		Game:       gameParams,
		IDCounters: counters,
		Actors:     entries,
		Area:       areaToSpecDTO(ar, areaSpec),
	}
	return Save(sf, path)
}

// Reconstruct builds a *state.State from a loaded SaveFile.
// Regenerates the area from the saved spec+seed, restores actor positions,
// and returns the state and raw game params. Nothing is restored or built
// unless every saved actor decodes and every reference it holds resolves.
func Reconstruct(sf savedata.SaveFile, fac *state.Factory) (*state.State, map[string]any, error) {
	actorParams, err := checkActors(sf, fac)
	if err != nil {
		return nil, nil, err
	}

	types.RestoreIDCounters(
		sf.IDCounters.Actor,
		sf.IDCounters.FeatureInstance,
		sf.IDCounters.ClassInstance,
		sf.IDCounters.Spell,
		sf.IDCounters.ItemInstance,
		sf.IDCounters.Area,
	)

	nl := types.GridLayer{
		Kind:        types.GridGeneratorKind(sf.Area.Algo.Kind),
		Scale:       sf.Area.Algo.Scale,
		Weight:      sf.Area.Algo.Weight,
		Octaves:     sf.Area.Algo.Octaves,
		Persistence: sf.Area.Algo.Persistence,
		Iterations:  sf.Area.Algo.Iterations,
		FillRatio:   sf.Area.Algo.FillRatio,
	}

	spec := types.AreaGenerationSpec{
		Width:  sf.Area.Width,
		Height: sf.Area.Height,
		Algo:   nl,
		Seed:   sf.Area.Seed,
	}
	gen := pcg_area.Generator{Spec: spec, Rng: rand.NewSeeded(spec.Seed)}
	gw, err := gen.Generate()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to regenerate area: %w", err)
	}
	for _, ae := range sf.Area.ActorPos {
		gw.Area.ActorPos[types.ActorID(ae.ActorID)] = types.Pos{X: ae.Pos.X, Y: ae.Pos.Y}
	}
	for _, oe := range sf.Area.Occupant {
		gw.Area.Occupant[types.Pos{X: oe.Pos.X, Y: oe.Pos.Y}] = types.ActorID(oe.ActorID)
	}

	s, err := fac.NewState(state.StateConfig{Area: gw.Area, AreaSpec: spec})
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create state: %w", err)
	}

	for i, entry := range sf.Actors {
		actor, err := fac.NewActor(actorParams[i])
		if err != nil {
			return nil, nil, fmt.Errorf("failed to reconstruct actor %d: %w", entry.ID, err)
		}
		s.Actors[actor.ID()] = actor
	}

	return s, sf.Game, nil
}

// checkActors decodes every saved actor and confirms that the content and
// features it refers to are loaded. It builds nothing and reports every
// problem at once. The returned params are in the order of sf.Actors.
func checkActors(sf savedata.SaveFile, fac *state.Factory) ([]map[string]any, error) {
	actorParams := make([]map[string]any, len(sf.Actors))
	var unreadable, unresolved []error
	for i, entry := range sf.Actors {
		params, err := entryToParams(entry)
		if err != nil {
			unreadable = append(unreadable, fmt.Errorf("actor %d: %w", entry.ID, err))
			continue
		}
		actorParams[i] = params
		for _, err := range checkReferences(params, fac) {
			unresolved = append(unresolved, fmt.Errorf("actor %d: %w", entry.ID, err))
		}
	}

	var err error
	if len(unreadable) > 0 {
		err = fmt.Errorf("failed to read saved actors:\n%w", errors.Join(unreadable...))
	}
	if len(unresolved) > 0 {
		err = errors.Join(err, fmt.Errorf(
			"the save needs content that is not loaded:\n%w\nthe content directory must supply these entries; choose another directory with --content-dir",
			errors.Join(unresolved...),
		))
	}
	if err != nil {
		return nil, err
	}
	return actorParams, nil
}

// checkReferences returns an error for each class, spell, species, background,
// item or feature the decoded actor refers to that fac cannot supply, and for
// each saved item template that no longer fits its item.
func checkReferences(params map[string]any, fac *state.Factory) []error {
	var errs []error

	classes, _ := params["classes"].(map[types.ClassKey]types.ClassProgress)
	for _, key := range slices.Sorted(maps.Keys(classes)) {
		if _, ok := fac.Registry.Classes.Get(key); !ok {
			errs = append(errs, fmt.Errorf("class %q", key))
		}
		spells := slices.Concat(classes[key].KnownSpells, classes[key].PreparedSpells)
		slices.Sort(spells)
		for _, spell := range slices.Compact(spells) {
			if _, ok := fac.Registry.Spells.Get(spell); !ok {
				errs = append(errs, fmt.Errorf("spell %q", spell))
			}
		}
	}

	// The demo goblin's species is a label with no catalog entry.
	species, _ := params["species"].(string)
	switch key := types.SpeciesKey(species); key {
	case "", types.SpeciesUnknown, types.SpeciesGoblin:
	default:
		if _, ok := fac.Registry.Species.Get(key); !ok {
			errs = append(errs, fmt.Errorf("species %q", key))
		}
	}
	background, _ := params["background"].(string)
	switch key := types.BackgroundKey(background); key {
	case "", types.BackgroundUnknown:
	default:
		if _, ok := fac.Registry.Backgrounds.Get(key); !ok {
			errs = append(errs, fmt.Errorf("background %q", key))
		}
	}

	inventory, _ := params["inventory"].([]types.ItemSpec)
	for _, item := range inventory {
		if !fac.ItemRegistry.Has(item.Key) {
			errs = append(errs, fmt.Errorf("item %q", item.Key))
			continue
		}
		tmpl, ok := item.Params["spec"].(types.ItemTemplate)
		if !ok {
			continue
		}
		for _, err := range registry.CheckItemKind(tmpl) {
			errs = append(errs, fmt.Errorf("item %q: saved template: %w", item.Key, err))
		}
		if category, ok := fac.ItemRegistry.Category(item.Key); ok && category != tmpl.Category {
			errs = append(errs, fmt.Errorf("item %q: saved as %q, loaded as %q", item.Key, tmpl.Category, category))
		}
	}

	features, _ := params["features"].([]feature.FeatureSpec)
	for _, feat := range features {
		if !fac.FeatureRegistry.Has(feat.Type) {
			errs = append(errs, fmt.Errorf("feature %q", feat.Type))
		}
	}

	effects, _ := params["effects"].([]types.Effect)
	for _, eff := range effects {
		if key, ok := effect.FeatureTypeKeyForEffect(eff.Type); ok && !fac.FeatureRegistry.Has(key) {
			errs = append(errs, fmt.Errorf("feature %q for effect %q", key, eff.Type))
		}
		if eff.SpellKey != "" {
			if _, ok := fac.Registry.Spells.Get(eff.SpellKey); !ok {
				errs = append(errs, fmt.Errorf("spell %q for effect %q", eff.SpellKey, eff.Type))
			}
		}
	}

	return errs
}

// actorToEntry serializes an actor to a SaveFile entry from ToParams().Get().
func actorToEntry(a *state.Actor) savedata.ActorEntry {
	p := a.ToParams()
	params := make(map[string]any, len(p))
	for k, param := range p {
		params[k] = param.Get()
	}
	id, _ := params["id"].(uint64)
	return savedata.ActorEntry{ID: id, Params: params}
}

// entryToParams converts a loaded ActorEntry back to the map[string]any that
// state.Factory.NewActor expects. JSON round-trip decodes structs as map[string]any
// and numbers as float64; this function restores the proper Go types.
func entryToParams(entry savedata.ActorEntry) (map[string]any, error) {
	result := maps.Clone(entry.Params)

	// Re-marshal struct types that JSON decoded as map[string]any back to proper Go types.
	remarshalStruct(result, "stats", new(types.Stats))
	remarshalStruct(result, "spell_slot_state", new(types.SpellSlotState))
	remarshalStruct(result, "action_economy", new(types.TurnBudget))

	// effects: []any{map} → []types.Effect
	if v, ok := result["effects"]; ok {
		data, err := json.Marshal(v)
		if err != nil {
			return nil, fmt.Errorf("effects: %w", err)
		}
		var effs []types.Effect
		if err := json.Unmarshal(data, &effs); err != nil {
			return nil, fmt.Errorf("effects: %w", err)
		}
		result["effects"] = effs
	}

	// classes: map[string]any → map[types.ClassKey]types.ClassProgress
	if v, ok := result["classes"]; ok {
		if _, already := v.(map[types.ClassKey]types.ClassProgress); !already {
			if clsRaw, ok := v.(map[string]any); ok {
				cls := make(map[types.ClassKey]types.ClassProgress, len(clsRaw))
				for k, lv := range clsRaw {
					ck := types.ClassKey(k)
					switch val := lv.(type) {
					case float64: // old format: just a level number
						cls[ck] = types.ClassProgress{Class: ck, Level: int(val)}
					case int:
						cls[ck] = types.ClassProgress{Class: ck, Level: val}
					case map[string]any: // new format: {Level, KnownSpells, PreparedSpells, Resources}
						cp := types.ClassProgress{Class: ck}
						if l, ok := val["Level"].(float64); ok {
							cp.Level = int(l)
						}
						if ks, ok := val["KnownSpells"].([]any); ok {
							for _, s := range ks {
								if sk, ok := s.(string); ok {
									cp.KnownSpells = append(cp.KnownSpells, types.SpellKey(sk))
								}
							}
						}
						if ps, ok := val["PreparedSpells"].([]any); ok {
							for _, s := range ps {
								if sk, ok := s.(string); ok {
									cp.PreparedSpells = append(cp.PreparedSpells, types.SpellKey(sk))
								}
							}
						}
						if res, ok := val["Resources"].(map[string]any); ok {
							cp.Resources = make(map[types.ResourceKey]*types.Resource, len(res))
							for rk, rv := range res {
								if rm, ok := rv.(map[string]any); ok {
									r := &types.Resource{}
									if used, ok := rm["Used"].(float64); ok {
										r.Used = int(used)
									}
									if uses, ok := rm["Uses"].(float64); ok {
										r.Uses = int(uses)
									}
									cp.Resources[types.ResourceKey(rk)] = r
								}
							}
						}
						cls[ck] = cp
					}
				}
				result["classes"] = cls
			}
		}
	}

	// features: []any{map{Type,ID,Params}} → []feature.FeatureSpec
	// FeatureSpec has no JSON tags so Go marshals field names as-is (capitalized).
	if v, ok := result["features"]; ok {
		if _, already := v.([]feature.FeatureSpec); !already {
			if featsRaw, ok := v.([]any); ok {
				feats := make([]feature.FeatureSpec, 0, len(featsRaw))
				for _, fr := range featsRaw {
					fm, ok := fr.(map[string]any)
					if !ok {
						continue
					}
					typeStr, _ := fm["Type"].(string)
					id, _ := fm["ID"].(float64)
					paramsRaw, _ := fm["Params"].(map[string]any)
					feats = append(feats, feature.FeatureSpec{
						Type:   types.FeatureKey(typeStr),
						ID:     types.FeatureInstanceID(id),
						Params: paramsRaw,
					})
				}
				result["features"] = feats
			}
		}
	}

	// inventory: []any{map{Key,Params}} → []types.ItemSpec
	// ItemSpec has no JSON tags so Go marshals field names as-is (capitalized).
	if v, ok := result["inventory"]; ok {
		if _, already := v.([]types.ItemSpec); !already {
			if invRaw, ok := v.([]any); ok {
				inv := make([]types.ItemSpec, 0, len(invRaw))
				for _, ir := range invRaw {
					im, ok := ir.(map[string]any)
					if !ok {
						continue
					}
					keyStr, _ := im["Key"].(string)
					paramsRaw, _ := im["Params"].(map[string]any)
					if raw, ok := paramsRaw["spec"]; ok {
						tmpl, err := decodeItemTemplate(raw)
						if err != nil {
							return nil, fmt.Errorf("item %s spec: %w", keyStr, err)
						}
						paramsRaw["spec"] = tmpl
					}
					inv = append(inv, types.ItemSpec{
						Key:    types.ItemKey(keyStr),
						Params: paramsRaw,
					})
				}
				result["inventory"] = inv
			}
		}
	}

	// equipment: map{Weapon,Armor} → types.ActorEquipmentSpec
	// ActorEquipmentSpec has no JSON tags so Go marshals field names as-is (capitalized).
	if v, ok := result["equipment"]; ok {
		if _, already := v.(types.ActorEquipmentSpec); !already {
			if eqRaw, ok := v.(map[string]any); ok {
				eq := types.ActorEquipmentSpec{}
				if w, ok := eqRaw["Weapon"].(float64); ok {
					eq.Weapon = types.ItemInstanceID(uint64(w))
				}
				if a, ok := eqRaw["Armor"].(float64); ok {
					eq.Armor = types.ItemInstanceID(uint64(a))
				}
				result["equipment"] = eq
			}
		}
	}

	// groups: []any{string} → []types.GroupKey
	if v, ok := result["groups"]; ok {
		if raw, ok := v.([]any); ok {
			keys := make([]types.GroupKey, 0, len(raw))
			for _, r := range raw {
				s, _ := r.(string)
				k := types.GroupKey(s)
				if _, ok := faction.Lookup(k); !ok {
					return nil, fmt.Errorf("unknown group %q", s)
				}
				keys = append(keys, k)
			}
			result["groups"] = keys
		}
	}

	return result, nil
}

// decodeItemTemplate rebuilds an item template from its JSON-decoded entry.
func decodeItemTemplate(raw any) (types.ItemTemplate, error) {
	data, err := json.Marshal(raw)
	if err != nil {
		return types.ItemTemplate{}, err
	}
	var tmpl types.ItemTemplate
	if err := json.Unmarshal(data, &tmpl); err != nil {
		return types.ItemTemplate{}, err
	}
	return tmpl, nil
}

// remarshalStruct re-marshals a JSON-decoded map[string]any value to the concrete
// type pointed to by dst, then stores the dereferenced value back in m[key].
// If v is already the correct type or conversion fails, m[key] is left unchanged.
func remarshalStruct[T any](m map[string]any, key string, dst *T) {
	v, ok := m[key]
	if !ok {
		return
	}
	if _, already := v.(T); already {
		return
	}
	data, err := json.Marshal(v)
	if err != nil {
		return
	}
	if err := json.Unmarshal(data, dst); err == nil {
		m[key] = *dst
	}
}

func areaToSpecDTO(ar *area.Area, spec types.AreaGenerationSpec) savedata.AreaSpecDTO {
	nl := savedata.GridLayerDTO{
		Kind:        string(spec.Algo.Kind),
		Scale:       spec.Algo.Scale,
		Weight:      spec.Algo.Weight,
		Octaves:     spec.Algo.Octaves,
		Persistence: spec.Algo.Persistence,
		Iterations:  spec.Algo.Iterations,
		FillRatio:   spec.Algo.FillRatio,
	}
	dto := savedata.AreaSpecDTO{
		Width:  spec.Width,
		Height: spec.Height,
		Algo:   nl,
		Seed:   spec.Seed,
	}
	for actorID, pos := range ar.ActorPos {
		dto.ActorPos = append(dto.ActorPos, savedata.ActorPosEntry{
			ActorID: uint64(actorID),
			Pos:     savedata.PosEntry{X: pos.X, Y: pos.Y},
		})
	}
	for pos, actorID := range ar.Occupant {
		dto.Occupant = append(dto.Occupant, savedata.OccupantEntry{
			Pos:     savedata.PosEntry{X: pos.X, Y: pos.Y},
			ActorID: uint64(actorID),
		})
	}
	return dto
}
