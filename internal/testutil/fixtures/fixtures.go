// Package fixtures holds the content definitions tests run against and sets
// them as the global registry set. A test package that reads
// registry.GlobalRegistry imports it for that side effect:
//
//	import _ "github.com/dbd/ShellQuest/internal/testutil/fixtures"
//
// The definitions are independent of the shipped content directory.
package fixtures

import (
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func init() {
	set := registry.NewEmpty()

	set.Classes.MustRegister(Barbarian())
	set.Classes.MustRegister(Fighter())
	set.Classes.MustRegister(Wizard())

	set.Species.MustRegister(Human())

	set.Spells.MustRegister(FireBolt())
	set.Spells.MustRegister(BurningHands())
	set.Spells.MustRegister(MagicMissile())
	set.Spells.MustRegister(Shield())
	set.Spells.MustRegister(Thunderwave())

	for _, tmpl := range []*types.ItemTemplate{
		TemplateUnarmedStrike(), TemplateDagger(), TemplateLongsword(), TemplateLeather(), TemplatePlate(),
	} {
		if err := set.Items.RegisterTemplate(*tmpl); err != nil {
			panic(err)
		}
	}

	registry.GlobalRegistry = set
}
