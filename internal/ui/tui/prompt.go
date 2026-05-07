package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/dbd/ShellQuest/internal/trace"
)

func handlePromptInput(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	p := m.frame.PromptCtx
	if p.Boolean {
		switch msg.String() {
		case "y":
			p.Yes = true
			if err := m.cl.PromptResponse(p); err != nil {
				m.frame.Log = append(m.frame.Log, trace.ErrorEvent("failed to respond to prompt", err))
			}
		case "n":
			p.Yes = false
			if err := m.cl.PromptResponse(p); err != nil {
				m.frame.Log = append(m.frame.Log, trace.ErrorEvent("failed to respond to prompt", err))
			}
		}
	} else if len(p.Options) > 0 {
		key := msg.String()
		for i := range p.Options {
			if key == fmt.Sprintf("%d", i+1) {
				p.Choice = i
				if err := m.cl.PromptResponse(p); err != nil {
					m.frame.Log = append(m.frame.Log, trace.ErrorEvent("failed to respond to prompt", err))
				}
				break
			}
		}
	}
	return m, nil
}

func renderRerollPrompt(ctx RenderCtx, width, height int) string {
	p := ctx.frame.PromptCtx
	var b strings.Builder
	b.WriteString(p.Title + "\n")
	b.WriteString(p.Description + "\n")
	if p.Boolean {
		b.WriteString("y or n")
	} else {
		for i, opt := range p.Options {
			b.WriteString(fmt.Sprintf("%d) %s\n", i+1, opt))
		}
	}
	return PopupBorderStyle.Width(width).Height(height).Render(b.String())
}
