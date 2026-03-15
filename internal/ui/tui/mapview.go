package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/dbd/ShellQuest/internal/client"
)

func renderMap(frame client.Frame, width, height int) string {
	style := lipgloss.NewStyle().
		Width(width).Height(height).
		Border(lipgloss.NormalBorder())
	var b strings.Builder
	for _, y := range frame.Map.Glyphs {
		for i, x := range y {
			b.WriteRune(x)
			if i < len(y)-1 {
				b.WriteByte(' ')
			}
		}
		b.WriteByte('\n')

	}
	return style.Render(b.String())
}
