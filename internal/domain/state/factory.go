package state

import "github.com/dbd/ShellQuest/internal/domain/feature"

// Factory creates actors from templates
type Factory struct {
	//speciesRegistry *species.Registry
	featureRegistry *feature.Registry
}
