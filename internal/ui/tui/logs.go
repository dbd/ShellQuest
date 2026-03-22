package tui

import (
	"fmt"
	"strings"
)

func renderLogs(ctx RenderCtx, width, height int) string {
	var b strings.Builder
	maxLines := height - 2
	if maxLines < 1 {
		maxLines = 1
	}
	logs := ctx.frame.Log
	if len(logs) > maxLines {
		logs = logs[len(logs)-maxLines:]
	}
	for _, e := range logs {
		fmt.Fprintf(&b, "[%s] %s\n", e.Scope, e.Kind)
	}
	ctx.logsView.SetContent(b.String())
	return LogsBorderStyle.Width(width).Height(height).Render(b.String())
}
