package state

import (
	"github.com/dbd/ShellQuest/internal/domain/effect"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// ActorConfig holds configuration for creating an actor
type ActorConfig struct {
	ActorID       types.ActorID
	Name          string
	Hp            int
	Maxhp         int
	BaseMoveSpeed types.DistanceFeet
	Inventory     types.Inventory
}

// NewActor creates a new actor from configuration
func (f *Factory) NewActor(cfg ActorConfig) (*Actor, error) {
	var stats types.Stats
	var allegiance types.Allegiance
	// Determine HP values (use provided or use species defaults)
	hp := cfg.Hp
	maxHP := cfg.Maxhp
	baseMoveSpeed := cfg.BaseMoveSpeed

	fm := feature.NewManager()
	fm.Add(feature.NewOpportunityAttack())
	em := effect.NewManager()

	// Determine ActorID (use provided or generate new)
	actorID := cfg.ActorID
	if actorID == 0 {
		actorID = types.NewActorID()
	}

	// Create base actor instance
	a := &Actor{
		id:            actorID,
		name:          cfg.Name,
		baseStats:     stats,
		hp:            hp,
		maxHp:         maxHP,
		features:      fm,
		effects:       em,
		allegiance:    allegiance,
		baseMoveSpeed: baseMoveSpeed,
		inventory:     cfg.Inventory,
	}

	return a, nil
}
