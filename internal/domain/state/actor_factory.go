package state

import (
	"fmt"
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/effect"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/utils"
)

// NewActor creates an actor from params, for both new and saved actors. After
// applying params it adds default features and class, species and background
// grants; each skips anything already present, so a saved actor is unchanged.
func (f *Factory) NewActor(params map[string]any) (*Actor, error) {
	a := &Actor{
		features: feature.NewManager(),
		effects:  effect.NewManager(),
	}
	err := f.applyActorParams(a, params)

	if !a.features.HasType(types.FeatureOpportunityAttack) {
		a.addFeature(feature.NewOpportunityAttack())
	}
	if !a.features.HasType(types.FeatureDash) {
		a.addFeature(feature.NewDash())
	}
	if !a.features.HasType(types.FeatureSpellReaction) {
		a.addFeature(feature.NewSpellReaction(feature.Ctx{OwnerID: a.ID()}))
	}
	if a.inventory.GetKey(types.ItemKeyWeaponUnarmedStrike) == nil {
		unarmed, er := registry.GlobalRegistry.Items.NewWithParams(types.ItemKeyWeaponUnarmedStrike, nil, items.Ctx{OwnerID: a.ID()})
		if er != nil {
			err = utils.WrapError(err, er)
		} else {
			a.inventory = append(a.inventory, &unarmed)
			if a.equipment.Weapon == nil {
				equipItem(a, unarmed.ID())
			}
		}
	}
	grantFeature := func(key types.FeatureKey, params map[string]any, ctx feature.Ctx) {
		if a.features.HasType(key) {
			return
		}
		if f.FeatureRegistry == nil {
			err = utils.WrapError(err, fmt.Errorf("factory missing feature registry: cannot grant %v", key))
			return
		}
		feat, er := f.FeatureRegistry.NewWithParams(key, params, ctx)
		if er != nil {
			err = utils.WrapError(err, er)
			return
		}
		a.addFeature(feat)
	}

	for ck, cp := range a.classes {
		spells := slices.Concat(cp.KnownSpells, cp.PreparedSpells)
		slices.Sort(spells)
		for _, key := range slices.Compact(spells) {
			if _, ok := registry.GlobalRegistry.Spells.Get(key); !ok {
				err = utils.WrapError(err, fmt.Errorf("unknown spell: %v", key))
			}
		}
		cspec, ok := registry.GlobalRegistry.Classes.Get(ck)
		if !ok {
			err = utils.WrapError(err, fmt.Errorf("unknown class: %v", ck))
			continue
		}
		for level := 1; level <= cp.Level; level++ {
			for _, gf := range grantClassLevel(a, cspec, level) {
				grantFeature(gf.Key, gf.Params, feature.Ctx{OwnerID: a.ID(), ClassKey: gf.ClassKey})
			}
		}
	}

	if a.species != "" {
		if sspec, ok := registry.GlobalRegistry.Species.Get(a.species); ok {
			for _, grant := range sspec.Features {
				if grant.Level <= a.TotalLevel() {
					for _, key := range grant.GrantFeatures {
						grantFeature(key, nil, feature.Ctx{OwnerID: a.ID()})
					}
				}
			}
		}
	}

	if a.background != "" {
		if bspec, ok := registry.GlobalRegistry.Backgrounds.Get(a.background); ok {
			existing := a.effects.GetAll(types.EffectGrantedProficiency)
			covered := false
			for _, e := range existing {
				allIn := true
				for k := range bspec.Proficiencies {
					if !e.GrantedProficiency.Has(k) {
						allIn = false
						break
					}
				}
				if allIn {
					covered = true
					break
				}
			}
			if !covered && len(bspec.Proficiencies) > 0 {
				_ = a.addEffect(&types.Effect{
					Type:               types.EffectGrantedProficiency,
					Duration:           types.DurationIndefinite,
					GrantedProficiency: bspec.Proficiencies,
				})
			}
			for _, key := range bspec.GrantFeatures {
				grantFeature(key, nil, feature.Ctx{OwnerID: a.ID()})
			}
		}
	}

	return a, err
}

// applyActorParams applies params to the actor and builds its effects,
// features, inventory and equipment from them. Equipment is applied after
// inventory so equipped items can be looked up.
func (f *Factory) applyActorParams(a *Actor, params map[string]any) error {
	bp := a.ToParams()
	types.ApplyParams(bp, params)
	var err error
	for _, key := range []string{"effects", "features", "inventory", "equipment"} {
		v, ok := params[key]
		if !ok {
			p, ok := bp[key]
			if !ok {
				continue
			}
			v = p.Get()
		}
		switch key {
		case "effects":
			effs, ok := v.([]types.Effect)
			if !ok {
				continue
			}
			for _, eff := range effs {
				err = utils.WrapError(err, a.addEffect(&eff))
			}
		case "features":
			feats, ok := v.([]feature.FeatureSpec)
			if !ok {
				continue
			}
			if len(feats) == 0 {
				continue
			}
			if f.FeatureRegistry == nil {
				err = utils.WrapError(err, fmt.Errorf("factory missing feature registry"))
				continue
			}
			for _, fs := range feats {
				// Version-1 saves may contain one instance per spell. Retain the first
				// ID and ignore legacy spell params; new saves contain one generic feature.
				if fs.Type == types.FeatureSpellReaction && a.features.HasType(fs.Type) {
					continue
				}
				feat, er := f.FeatureRegistry.NewWithParams(fs.Type, fs.Params, feature.Ctx{OwnerID: a.ID(), ID: fs.ID})
				if er != nil {
					err = utils.WrapError(err, er)
				} else {
					a.addFeature(feat)
				}
			}
		case "inventory":
			itms, ok := v.([]types.ItemSpec)
			if !ok {
				continue
			}
			if len(itms) == 0 {
				continue
			}
			if f.ItemRegistry == nil {
				err = utils.WrapError(err, fmt.Errorf("factory missing item registry"))
				continue
			}
			for _, fs := range itms {
				i, er := f.ItemRegistry.NewWithParams(fs.Key, fs.Params, items.Ctx{OwnerID: a.ID()})
				if er != nil {
					err = utils.WrapError(err, er)
				} else {
					a.inventory = append(a.inventory, &i)
				}
			}
		case "equipment":
			e, ok := v.(types.ActorEquipmentSpec)
			if !ok {
				continue
			}
			if e.Armor != types.InvalidItemInstanceID {
				equipItem(a, e.Armor)
			}
			if e.Weapon != types.InvalidItemInstanceID {
				equipItem(a, e.Weapon)
			}
		}
	}
	return err
}
