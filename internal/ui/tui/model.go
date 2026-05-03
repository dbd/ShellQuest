package tui

import (
	"time"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/lipgloss"
	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/game"
	"github.com/dbd/ShellQuest/internal/trace"
)

type frameMsg struct {
	frame *client.Frame
}

type chordMsg struct{}

func waitForFrame(cl *client.Client) tea.Cmd {
	return func() tea.Msg { return frameMsg{frame: cl.Next()} }
}

type Model struct {
	cl                   *client.Client
	v                    tea.View
	frame                *client.Frame
	width, height        int
	rctx                 RenderCtx
	sink                 trace.Sink
	pendingDX, pendingDY int
	pendingMovementKey   bool
	camX, camY           int
}

func NewModel(cl *client.Client) Model {
	lv := viewport.New()
	rl := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	tl := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	sl := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	v := tea.NewView("")
	v.AltScreen = true
	rctx := RenderCtx{
		logsView:      &lv,
		reactionsList: &rl,
		targetList:    &tl,
		spellList:     &sl,
	}
	return Model{v: v, cl: cl, rctx: rctx, sink: cl.Sink}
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
		m.rctx.targetList.SetHeight((m.height - 6) / 2)
		m.rctx.targetList.SetWidth((m.width - 4) / 3)
		m.rctx.spellList.SetHeight((m.height - 6) / 2)
		m.rctx.spellList.SetWidth((m.width - 4) / 3)
		m.updateCamera()
	case frameMsg:
		m.frame = msg.frame
		m.rctx.frame = *m.frame
		m.updateCamera()
		return m, waitForFrame(m.cl)
	case chordMsg:
		if m.pendingMovementKey {
			m.pendingMovementKey = false
			err := m.cl.MoveXY(m.pendingDX, m.pendingDY)
			if err != nil {
				m.frame.Log = append(m.frame.Log, trace.ErrorEvent("failed to move", err))
			}
		}
	case tea.KeyMsg:
		if m.frame.RerollPending {
			switch msg.String() {
			case "y":
				err := m.cl.Reroll(true)
				if err != nil {
					m.frame.Log = append(m.frame.Log, trace.ErrorEvent("Failed to reroll", err))
				}
				return m, nil
			case "n":
				err := m.cl.Reroll(true)
				if err != nil {
					m.frame.Log = append(m.frame.Log, trace.ErrorEvent("Failed to reroll", err))
				}
				return m, nil
			default:
				return m, cmd
			}
		}
		if m.frame.ReactionPending {
			switch msg.String() {
			case "enter":
				if sel, ok := m.rctx.reactionsList.SelectedItem().(game.ReactionOption); ok {
					m.sink.Emit(&trace.EventRaw{Name: "sending intent",
						Fields: map[string]any{"featureID": sel.FeatureInstanceID}})
					err := m.cl.React(sel.FeatureInstanceID)
					if err != nil {
						m.frame.Log = append(m.frame.Log, trace.ErrorEvent("Failed to react", err))
					}
				}
				return m, nil
			case "q":
				err := m.cl.React(types.InvalidFeatureInstanceID)
				if err != nil {
					m.frame.Log = append(m.frame.Log, trace.ErrorEvent("Failed to react", err))
				}
				return m, nil
			default:
				var rl list.Model
				rl, cmd = m.rctx.reactionsList.Update(msg)
				m.rctx.reactionsList = &rl
				return m, cmd
			}
		}
		if m.frame.TargetingPending {
			switch msg.String() {
			case "enter":
				if sel, ok := m.rctx.targetList.SelectedItem().(client.TargetItem); ok {
					m.sink.Emit(&trace.EventRaw{Name: "sending attack intent",
						Fields: map[string]any{"target": sel.ID}})
					err := m.cl.Attack(sel.ID)
					if err != nil {
						m.frame.Log = append(m.frame.Log, trace.ErrorEvent("Failed to attack", err))
					}
				}
				return m, nil
			case "q":
				m.frame.TargetingPending = false
				return m, nil
			default:
				var tl list.Model
				tl, cmd = m.rctx.targetList.Update(msg)
				m.rctx.targetList = &tl
				return m, cmd
			}
		}
		if m.frame.SpellSelectPending {
			switch msg.String() {
			case "enter":
				if sel, ok := m.rctx.spellList.SelectedItem().(client.SpellItem); ok {
					m.sink.Emit(&trace.EventRaw{Name: "sending cast intent",
						Fields: map[string]any{"spellKey": sel.Key}})
					// Open targeting dialog. Targeting is going to have to support multiple selections and duplicate selections aoe
				}
				return m, nil
			case "q":
				m.frame.SpellSelectPending = false
				return m, nil
			default:
				var sl list.Model
				sl, cmd = m.rctx.spellList.Update(msg)
				m.rctx.spellList = &sl
				return m, cmd
			}
		}
		switch msg.String() {
		case "q", "ctrl+c":
			if m.frame.ReactionPending {
				break
			}
			return m, tea.Quit
		}
		if !m.frame.NeedsInput {
			break
		}
		switch msg.String() {
		case "S":
			m.cl.Save()
		case "w", "a", "s", "d":
			var dx, dy int
			switch msg.String() {
			case "w":
				dy = -1
			case "s":
				dy = 1
			case "a":
				dx = -1
			case "d":
				dx = 1
			}
			if m.pendingMovementKey {
				m.pendingMovementKey = false
				err := m.cl.MoveXY(m.pendingDX+dx, m.pendingDY+dy)
				if err != nil {
					m.frame.Log = append(m.frame.Log, trace.ErrorEvent("failed to move", err))
				}
			} else {
				m.pendingDX, m.pendingDY = dx, dy
				m.pendingMovementKey = true
				return m, tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg { return chordMsg{} })
			}
		case "A":
			caf := m.cl.CurrentActorFrame()
			if len(m.cl.ValidTargets(caf.Weapon.TargetSpec)) == 0 {
				m.frame.Log = append(m.frame.Log, trace.ErrorEvent("no targets", nil))
			} else {
				m.frame.TargetingOptions = append(m.frame.TargetingOptions, m.cl.ValidTargets(caf.Weapon.TargetSpec)...)
				m.frame.TargetingPending = true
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

func (m *Model) updateCamera() {
	if m.frame == nil {
		return
	}
	h := m.height - 2
	w := m.width - 6
	sideW := w / 4
	mapW := w - sideW*2
	viewW := mapW - 2
	viewH := h - 2
	if viewW <= 0 || viewH <= 0 {
		return
	}
	p, ok := m.cl.PlayerPos()
	if !ok {
		return
	}
	mw := m.frame.Map.Width
	mh := m.frame.Map.Height
	m.camX = max(0, min(p.X-viewW/2, mw-viewW))
	m.camY = max(0, min(p.Y-viewH/2, mh-viewH))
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
		renderMap(m.rctx, mapW, h, m.camX, m.camY),
		renderLogs(m.rctx, sideW, h),
	)

	if m.frame != nil && m.frame.ReactionPending {
		var items []list.Item
		for _, o := range m.frame.ReactionOptions {
			items = append(items, o)
		}
		m.rctx.reactionsList.SetItems(items)
		modal := renderReactionsPicker(m.rctx, w/3, h/2)
		body = PlaceOverlayCentered(m.width/2, m.height/2, modal, body)
	}
	if m.frame != nil && m.frame.TargetingPending {
		var items []list.Item
		for _, t := range m.frame.TargetingOptions {
			items = append(items, t)
		}
		m.rctx.targetList.SetItems(items)
		modal := renderTargetPicker(m.rctx, w/3, h/2)
		body = PlaceOverlayCentered(m.width/2, m.height/2, modal, body)
	}
	if m.frame != nil && m.frame.RerollPending {
		modal := renderRerollPrompt(m.rctx, w/3, h/2)
		body = PlaceOverlayCentered(m.width/2, m.height/2, modal, body)
	}
	m.v.Content = body
	return m.v
}
