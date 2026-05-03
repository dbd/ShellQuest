package tui

import (
	"fmt"
	"strings"
)

func renderTargetPicker(ctx RenderCtx, width, height int) string {
	var b strings.Builder
	if ctx.TargetPicksLeft > 1 {
		b.WriteString(fmt.Sprintf("Select a target (%d remaining):\n", ctx.TargetPicksLeft))
	} else {
		b.WriteString("Select a target:\n")
	}
	b.WriteString(ctx.targetList.View())
	return PopupBorderStyle.Width(width).Height(height).Render(b.String())
}
