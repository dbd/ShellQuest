package save

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/faction"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	pcg_world "github.com/dbd/ShellQuest/internal/domain/procedural/world"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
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
// Callers pass actors, world, worldSpec, pre-flattened game params, and ID counters.
// All ActorEntry construction is handled internally.
func SaveState(
	actors map[types.ActorID]*state.Actor,
	w *world.World,
	worldSpec types.WorldGenerationSpec,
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
		World:      worldToSpecDTO(w, worldSpec),
	}
	return Save(sf, path)
}

// Reconstruct builds a *state.State from a loaded SaveFile.
// Regenerates the world from the saved spec+seed, restores actor positions,
// and returns the state and raw game params.
func Reconstruct(sf savedata.SaveFile, fac *state.Factory) (*state.State, map[string]any, error) {
	types.RestoreIDCounters(
		sf.IDCounters.Actor,
		sf.IDCounters.FeatureInstance,
		sf.IDCounters.ClassInstance,
		sf.IDCounters.Spell,
		sf.IDCounters.ItemInstance,
		sf.IDCounters.Area,
	)

	spec := types.WorldGenerationSpec{
		Width:      sf.World.Width,
		Height:     sf.World.Height,
		FillRatio:  sf.World.FillRatio,
		Iterations: sf.World.Iterations,
		Algo:       types.WorldAlgorithm(sf.World.Algo),
		Seed:       sf.World.Seed,
	}
	gen := pcg_world.WorldGenerator{Spec: spec, Rng: rand.NewSeeded(spec.Seed)}
	gw, err := gen.Generate()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to regenerate world: %w", err)
	}
	for _, ae := range sf.World.ActorPos {
		gw.World.ActorPos[types.ActorID(ae.ActorID)] = types.Pos{X: ae.Pos.X, Y: ae.Pos.Y}
	}
	for _, oe := range sf.World.Occupant {
		gw.World.Occupant[types.Pos{X: oe.Pos.X, Y: oe.Pos.Y}] = types.ActorID(oe.ActorID)
	}

	s, err := fac.NewState(state.StateConfig{World: gw.World, WorldSpec: spec})
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create state: %w", err)
	}

	for _, entry := range sf.Actors {
		params, err := entryToParams(entry)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to read actor %d: %w", entry.ID, err)
		}
		actor, err := fac.NewActor(params)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to reconstruct actor %d: %w", entry.ID, err)
		}
		s.Actors[actor.ID()] = actor
	}

	return s, sf.Game, nil
}

// effectEntry is a types.Effect as saved: its tags are written as their keys.
// The outer GrantedProficiency hides the embedded Tags field from encoding/json.
type effectEntry struct {
	types.Effect
	GrantedProficiency []string `json:",omitempty"`
}

// itemTemplateEntry is a types.ItemTemplate as saved, with the weapon and armor
// tags written as their keys.
type itemTemplateEntry struct {
	types.ItemTemplate
	Weapon *weaponSpecEntry `json:",omitempty"`
	Armor  *armorSpecEntry  `json:",omitempty"`
}

type weaponSpecEntry struct {
	types.WeaponSpec
	Tags []string `json:",omitempty"`
}

type armorSpecEntry struct {
	types.ArmorSpec
	Tags []string `json:",omitempty"`
}

func toItemTemplateEntry(t types.ItemTemplate) itemTemplateEntry {
	e := itemTemplateEntry{ItemTemplate: t}
	if t.Weapon != nil {
		e.Weapon = &weaponSpecEntry{WeaponSpec: *t.Weapon, Tags: tagKeys(t.Weapon.Tags)}
	}
	if t.Armor != nil {
		e.Armor = &armorSpecEntry{ArmorSpec: *t.Armor, Tags: tagKeys(t.Armor.Tags)}
	}
	return e
}

func (e itemTemplateEntry) template() (types.ItemTemplate, error) {
	t := e.ItemTemplate
	t.Weapon, t.Armor = nil, nil
	if e.Weapon != nil {
		tags, err := tagsFromKeys(e.Weapon.Tags)
		if err != nil {
			return types.ItemTemplate{}, fmt.Errorf("weapon: %w", err)
		}
		w := e.Weapon.WeaponSpec
		w.Tags = tags
		t.Weapon = &w
	}
	if e.Armor != nil {
		tags, err := tagsFromKeys(e.Armor.Tags)
		if err != nil {
			return types.ItemTemplate{}, fmt.Errorf("armor: %w", err)
		}
		a := e.Armor.ArmorSpec
		a.Tags = tags
		t.Armor = &a
	}
	return t, nil
}

// actorToEntry serializes an actor to a SaveFile entry from ToParams().Get().
// Values that encoding/json can't write, such as types.Tags, are converted here.
func actorToEntry(a *state.Actor) savedata.ActorEntry {
	p := a.ToParams()
	params := make(map[string]any, len(p))
	for k, param := range p {
		params[k] = param.Get()
	}
	if effs, ok := params["effects"].([]types.Effect); ok {
		entries := make([]effectEntry, len(effs))
		for i, e := range effs {
			entries[i] = effectEntry{Effect: e, GrantedProficiency: tagKeys(e.GrantedProficiency)}
		}
		params["effects"] = entries
	}
	if inv, ok := params["inventory"].([]types.ItemSpec); ok {
		for _, is := range inv {
			if t, ok := is.Params["spec"].(types.ItemTemplate); ok {
				is.Params["spec"] = toItemTemplateEntry(t)
			}
		}
	}
	id, _ := params["id"].(uint64)
	return savedata.ActorEntry{ID: id, Params: params}
}

// entryToParams converts a loaded ActorEntry back to the map[string]any that
// state.Factory.NewActor expects. JSON round-trip decodes structs as map[string]any
// and numbers as float64; this function restores the proper Go types.
func entryToParams(entry savedata.ActorEntry) (map[string]any, error) {
	result := make(map[string]any, len(entry.Params))
	for k, v := range entry.Params {
		result[k] = v
	}

	// Re-marshal struct types that JSON decoded as map[string]any back to proper Go types.
	remarshalStruct(result, "stats", new(types.Stats))
	remarshalStruct(result, "spell_slot_state", new(types.SpellSlotState))
	remarshalStruct(result, "action_economy", new(types.TurnBudget))

	// effects: []any{effectEntry} → []types.Effect
	if v, ok := result["effects"]; ok {
		data, err := json.Marshal(v)
		if err != nil {
			return nil, fmt.Errorf("effects: %w", err)
		}
		var entries []effectEntry
		if err := json.Unmarshal(data, &entries); err != nil {
			return nil, fmt.Errorf("effects: %w", err)
		}
		effs := make([]types.Effect, len(entries))
		for i, e := range entries {
			tags, err := tagsFromKeys(e.GrantedProficiency)
			if err != nil {
				return nil, fmt.Errorf("effect %s: %w", e.Type, err)
			}
			effs[i] = e.Effect
			effs[i].GrantedProficiency = tags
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
	var e itemTemplateEntry
	if err := json.Unmarshal(data, &e); err != nil {
		return types.ItemTemplate{}, err
	}
	return e.template()
}

// tagKeys returns the keys of tags, sorted so a save is stable.
func tagKeys(tags types.Tags) []string {
	keys := make([]string, 0, len(tags))
	for t := range tags {
		keys = append(keys, t.String())
	}
	slices.Sort(keys)
	return keys
}

// tagsFromKeys rebuilds tags from their keys. An unknown key is an error.
func tagsFromKeys(keys []string) (types.Tags, error) {
	if len(keys) == 0 {
		return nil, nil
	}
	tags := make(types.Tags, len(keys))
	for _, k := range keys {
		t := types.TagFromString(k)
		if t == nil {
			return nil, fmt.Errorf("unknown tag %q", k)
		}
		tags.Add(t)
	}
	return tags, nil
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

func worldToSpecDTO(w *world.World, spec types.WorldGenerationSpec) savedata.WorldSpecDTO {
	dto := savedata.WorldSpecDTO{
		Width:      spec.Width,
		Height:     spec.Height,
		FillRatio:  spec.FillRatio,
		Iterations: spec.Iterations,
		Algo:       string(spec.Algo),
		Seed:       spec.Seed,
	}
	for actorID, pos := range w.ActorPos {
		dto.ActorPos = append(dto.ActorPos, savedata.ActorPosEntry{
			ActorID: uint64(actorID),
			Pos:     savedata.PosEntry{X: pos.X, Y: pos.Y},
		})
	}
	for pos, actorID := range w.Occupant {
		dto.Occupant = append(dto.Occupant, savedata.OccupantEntry{
			Pos:     savedata.PosEntry{X: pos.X, Y: pos.Y},
			ActorID: uint64(actorID),
		})
	}
	return dto
}
