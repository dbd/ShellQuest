package tui

import (
	"strings"
)

func renderRerollPrompt(ctx RenderCtx, width, height int) string {
	var b strings.Builder
	b.WriteString("Reroll?\n")
	b.WriteString("Trigger: " + ctx.frame.RerollTrigger + "\n")
	b.WriteString("y or n")
	return PopupBorderStyle.Width(width).Height(height).Render(b.String())
}
