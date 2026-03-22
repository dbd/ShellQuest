package tui

import (
	"fmt"
	"strings"
)

func renderReactionsPicker(ctx RenderCtx, width, height int) string {
	var b strings.Builder
	b.WriteString("Select a reaction\n")
	for i, o := range ctx.frame.ReactionOptions {
		s := fmt.Sprintf("%d. %s\n", i+1, o.Name)
		b.WriteString(s)
		b.WriteString("\t" + o.Description)
	}
	return PopupBorderStyle.Width(width).Height(height).Render(b.String())
}
