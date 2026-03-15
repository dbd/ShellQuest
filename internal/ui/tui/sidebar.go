package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/dbd/ShellQuest/internal/client"
)

func renderSidebar(ctx RenderCtx, frame client.Frame, width, height int) string {
	style := lipgloss.NewStyle().
		Width(width).Height(height).
		Border(lipgloss.NormalBorder())
	var b strings.Builder
	for _, a := range frame.Actors {
		tag := ""
		if a.IsPlayerControlled {
			tag = " [p]"
		}
		fmt.Fprintf(&b, "%s%s\n", a.Name, tag)
		fmt.Fprintf(&b, "HP: %d/%d\n", a.HP, a.MaxHP)
		if a.IsPlayerControlled {
			weapon := a.WeaponName
			if weapon == "" {
				weapon = "-"
			}
			armor := a.ArmorName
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
	return style.Render(b.String())
}
