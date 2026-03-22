package tui

import (
	"strings"
)

func renderReactionsPicker(ctx RenderCtx, width, height int) string {
	var b strings.Builder
	b.WriteString("Select a reaction\n")
	b.WriteString(ctx.reactionsList.View())
	return PopupBorderStyle.Width(width).Height(height).Render(b.String())
}
