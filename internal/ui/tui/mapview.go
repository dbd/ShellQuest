package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/dbd/ShellQuest/internal/client"
)

func renderMap(ctx RenderCtx, frame client.Frame, width, height int) string {
	style := lipgloss.NewStyle().
		Width(width).Height(height).
		Border(lipgloss.NormalBorder())
	var b strings.Builder
	rows := frame.Map.Glyphs
	if height > 1 && len(rows) > height {
		rows = rows[:height]
	}
	for _, y := range rows {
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
