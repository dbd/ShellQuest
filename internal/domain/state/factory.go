package state

import (
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/feature/class"
	"github.com/dbd/ShellQuest/internal/domain/feature/effects"
	"github.com/dbd/ShellQuest/internal/domain/feature/species"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/items/armor"
	"github.com/dbd/ShellQuest/internal/domain/items/weapon"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/trace"
	"github.com/dbd/ShellQuest/internal/utils"
)

// Factory creates actors from templates
type Factory struct {
	FeatureRegistry *feature.Registry
	ItemRegistry    *items.Registry
	Registry        *registry.Registry
	Sink            trace.Sink
}

func NewFactory(fr *feature.Registry, ir *items.Registry, sink trace.Sink) (*Factory, error) {
	f := Factory{FeatureRegistry: fr, ItemRegistry: ir, Sink: sink}
	var err error
	if fr == nil {
		// register all the various features, not the actual classes as those in Registry
		f.FeatureRegistry = feature.NewRegistry()
		er := species.RegisterAll(f.FeatureRegistry)
		if er != nil {
			err = utils.WrapError(err, er)
		}
		er = class.RegisterAll(f.FeatureRegistry)
		if er != nil {
			err = utils.WrapError(err, er)
		}
		er = feature.RegisterAll(f.FeatureRegistry)
		if er != nil {
			err = utils.WrapError(err, er)
		}
		er = effects.RegisterAll(f.FeatureRegistry)
		if er != nil {
			err = utils.WrapError(err, er)
		}
	}
	if ir == nil {
		f.ItemRegistry = items.NewRegistry()
		er := weapon.RegisterWeapons(f.ItemRegistry)
		if er != nil {
			err = utils.WrapError(err, er)
		}
		er = armor.RegisterArmors(f.ItemRegistry)
		if er != nil {
			err = utils.WrapError(err, er)
		}
	}
	if f.Registry == nil {
		f.Registry = registry.GlobalRegistry
	}
	return &f, err
}
