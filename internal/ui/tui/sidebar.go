package tui

import (
	"fmt"
	"strings"
)

func renderSidebar(ctx RenderCtx, width, height int) string {
	var b strings.Builder
	for _, a := range ctx.frame.Actors {
		tag := ""
		if a.IsPlayerControlled {
			tag = " [p]"
		}
		fmt.Fprintf(&b, "%s%s\n", a.Name, tag)
		fmt.Fprintf(&b, "HP: %d/%d\n", a.HP, a.MaxHP)
		if a.IsPlayerControlled {
			weapon := a.Weapon.Name
			if weapon == "" {
				weapon = "-"
			}
			armor := a.Armor.Name
			if armor == "" {
				armor = "-"
			}
			fmt.Fprintf(&b, "Weapon: %s\n", weapon)
			fmt.Fprintf(&b, "Armor: %s\n", armor)
		}
		b.WriteByte('\n')
	}
	fmt.Fprint(&b, "Keymaps\n")
	fmt.Fprint(&b, "Attack: A\n")
	fmt.Fprint(&b, "Wait: .\n")
	fmt.Fprint(&b, "Quit: q/CTRL+c\n")
	return SidebarBorderStyle.Width(width).Height(height).Render(b.String())
}
