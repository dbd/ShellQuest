package tui

import (
	"strings"
)

func renderSpellPicker(ctx RenderCtx, width, height int) string {
	var b strings.Builder
	b.WriteString("Select a spell:\n")
	b.WriteString(ctx.spellList.View())
	return PopupBorderStyle.Width(width).Height(height).Render(b.String())
}
