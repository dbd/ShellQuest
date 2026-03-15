package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/dbd/ShellQuest/internal/client"
)

func renderLogs(ctx RenderCtx, frame client.Frame, width, height int) string {
	style := lipgloss.NewStyle().
		Width(width).Height(height).
		Border(lipgloss.NormalBorder())
	var b strings.Builder
	maxLines := height - 2
	if maxLines < 1 {
		maxLines = 1
	}
	logs := frame.Log
	if len(logs) > maxLines {
		logs = logs[len(logs)-maxLines:]
	}
	for _, e := range logs {
		fmt.Fprintf(&b, "[%s] %s\n", e.Scope, e.Kind)
	}
	ctx.logsView.SetContent(b.String())
	return style.Render(ctx.logsView.View())
}
