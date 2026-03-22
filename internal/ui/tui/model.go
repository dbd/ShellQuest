package tui

import (
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/lipgloss"
	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

type frameMsg struct {
	frame client.Frame
}

type item struct {
	title, desc string
}

func waitForFrame(cl *client.Client) tea.Cmd {
	return func() tea.Msg { return frameMsg{frame: cl.Next()} }
}

type Model struct {
	cl            *client.Client
	v             tea.View
	frame         client.Frame
	width, height int
	rctx          RenderCtx
}

func NewModel(cl *client.Client) Model {
	lv := viewport.New()
	rl := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	v := tea.NewView("")
	v.AltScreen = true
	return Model{v: v, cl: cl, rctx: RenderCtx{logsView: &lv, reactionsList: &rl}}
}

func (m Model) Init() tea.Cmd {
	return waitForFrame(m.cl)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.rctx.logsView.SetWidth(((m.width - 6) / 4) - 2)
		m.rctx.logsView.SetHeight(m.height - 4)
		m.rctx.reactionsList.SetHeight((m.height - 6) / 2)
		m.rctx.reactionsList.SetWidth((m.width - 4) / 3)
	case frameMsg:
		m.frame = msg.frame
		m.rctx.frame = m.frame
		return m, waitForFrame(m.cl)
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
		if !m.frame.NeedsInput {
			break
		}
		if m.frame.ReactionPending {
			var rl list.Model
			rl, cmd = m.rctx.reactionsList.Update(msg)
			m.rctx.reactionsList = &rl
		}
		switch msg.String() {
		case "w":
			err := m.cl.Move(client.Up)
			if err != nil {
				m.frame.Log = append(m.frame.Log, trace.ErrorEvent("Failed to move", err))
			}
		case "d":
			err := m.cl.Move(client.Right)
			if err != nil {
				m.frame.Log = append(m.frame.Log, trace.ErrorEvent("Failed to move", err))
			}
		case "s":
			err := m.cl.Move(client.Down)
			if err != nil {
				m.frame.Log = append(m.frame.Log, trace.ErrorEvent("Failed to move", err))
			}
		case "a":
			err := m.cl.Move(client.Left)
			if err != nil {
				m.frame.Log = append(m.frame.Log, trace.ErrorEvent("Failed to move", err))
			}
		case "A":
			err := m.cl.Attack(types.ActorID(2))
			if err != nil {
				m.frame.Log = append(m.frame.Log, trace.ErrorEvent("Failed to attack", err))
			}
		case ".":
			err := m.cl.EndTurn()
			if err != nil {
				m.frame.Log = append(m.frame.Log, trace.ErrorEvent("Failed to end turn", err))
			}
		}

	}
	return m, cmd
}

func (m Model) View() tea.View {
	// borders at top and bottom
	h := m.height - 2
	// borders between the elements
	w := m.width - 6
	sideW := w / 4
	mapW := w - sideW*2

	body := lipgloss.JoinHorizontal(lipgloss.Top,
		renderSidebar(m.rctx, sideW, h),
		renderMap(m.rctx, mapW, h),
		renderLogs(m.rctx, sideW, h),
	)

	if m.frame.ReactionPending {
		var items []list.Item
		for _, o := range m.frame.ReactionOptions {
			items = append(items, o)
		}
		m.rctx.reactionsList.SetItems(items)
		modal := renderReactionsPicker(m.rctx, w/3, h/2)
		body = PlaceOverlayCentered(m.width/2, m.height/2, modal, body)
	}
	m.v.Content = body
	return m.v
}
