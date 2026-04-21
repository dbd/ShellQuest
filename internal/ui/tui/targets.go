package tui

import (
	"strings"
)

func renderTargetPicker(ctx RenderCtx, width, height int) string {
	var b strings.Builder
	b.WriteString("Select a target:\n")
	b.WriteString(ctx.targetList.View())
	return PopupBorderStyle.Width(width).Height(height).Render(b.String())
}
