package tui

import (
	"fmt"
	"strings"

	"github.com/dbd/ShellQuest/internal/client"
)

func renderSidebar(ctx RenderCtx, width, height int) string {
	var b strings.Builder
	var pc client.ActorFrame
	found := false
	for _, a := range ctx.frame.Actors {
		if a.IsPlayerControlled {
			pc = a
			found = true
		}
	}
	if found {
		fmt.Fprintf(&b, "╒ %s ╕\n", pc.Name)
		fmt.Fprintf(&b, "HP: %d/%d\n", pc.HP, pc.MaxHP)
		weapon := pc.Weapon.Name
		if weapon != "" {
			fmt.Fprintf(&b, "Weapon: %s\n", weapon)
		}
		armor := pc.Armor.Name
		if armor != "" {
			fmt.Fprintf(&b, "Armor: %s\n", armor)
		}
	}

	b.WriteString("\n\n")
	fmt.Fprintf(&b, "╒   %s   ╕\n", ctx.frame.Mode)
	fmt.Fprintf(&b, "┝  Round: %d  ┥\n", ctx.frame.Round)
	for _, a := range ctx.frame.Actors {
		tag := ""
		if a.ID() == ctx.frame.CurrentActorFrame.ID() {
			tag = "*"
		}
		fmt.Fprintf(&b, " %s - %s", a.Name, tag)
		b.WriteByte('\n')
	}
	return SidebarBorderStyle.Width(width).Height(height).Render(b.String())
}
