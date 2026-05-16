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
		fmt.Fprintf(&b, "╒ %s ╕\n", PlayerStyle.Render(pc.Name))
		b.WriteString("╒ Classes ╕\n")
		for _, c := range pc.Classes {
			fmt.Fprintf(&b, "%s - %d \n", c.Name, c.Level)
		}
		hpStr := hpStyle(pc.HP, pc.MaxHP).Render(fmt.Sprintf("%d/%d", pc.HP, pc.MaxHP))
		fmt.Fprintf(&b, "HP: %s\n", hpStr)
		fmt.Fprintf(&b, "XP: %d\n", pc.XP)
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
	fmt.Fprintf(&b, "%s\n", TurnStyle.Render(fmt.Sprintf("╒   %s   ╕", ctx.frame.Mode)))
	fmt.Fprintf(&b, "┝  Round: %d  ┥\n", ctx.frame.Round)
	for _, a := range ctx.frame.Actors {
		isCurrent := a.ID() == ctx.frame.CurrentActorFrame.ID()
		nameStr := hpStyle(a.HP, a.MaxHP).Render(a.Name)
		if isCurrent {
			fmt.Fprintf(&b, " %s %s", TurnStyle.Render("▶"), nameStr)
		} else {
			fmt.Fprintf(&b, "   %s", nameStr)
		}
		b.WriteByte('\n')
	}
	return SidebarBorderStyle.Width(width).Height(height).Render(b.String())
}
