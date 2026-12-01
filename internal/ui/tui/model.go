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
	selectedSpell        *client.SpellItem
	selectedSlotLevel    int
	selectedTargets      []types.ActorID
	targetPicksLeft      int
	tilePickPending      bool
	slotPickPending      bool
	reactSpellPick       *reactSpellPick
	inventoryPending     bool
	cursorPos            types.Pos
}

func NewModel(cl *client.Client) Model {
	lv := viewport.New()
	rl := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	tl := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	sl := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	fl := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	il := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	v := tea.NewView("")
	v.AltScreen = true
	rctx := RenderCtx{
		logsView:      &lv,
		reactionsList: &rl,
		targetList:    &tl,
		spellList:     &sl,
		featureList:   &fl,
		inventoryList: &il,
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
		m.rctx.featureList.SetHeight((m.height - 6) / 2)
		m.rctx.featureList.SetWidth((m.width - 4) / 3)
		m.rctx.inventoryList.SetHeight((m.height - 6) / 2)
		m.rctx.inventoryList.SetWidth((m.width - 4) / 3)
		m.updateCamera()
	case frameMsg:
		if m.frame != nil {
			msg.frame.Log = append(m.frame.Log, msg.frame.Log...)
		}
		m.frame = msg.frame
		m.cl.SetFrame(msg.frame)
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
		if m.frame.PromptPending {
			return handlePromptInput(m, msg)
		}
		if m.frame.ReactionPending {
			return handleReactionInput(m, msg)
		}
		if m.tilePickPending {
			return handleTilePickInput(m, msg)
		}
		if m.slotPickPending {
			return handleSlotPickInput(m, msg)
		}
		if m.frame.TargetingPending {
			return handleTargetingInput(m, msg)
		}
		if m.frame.SpellSelectPending {
			return handleSpellSelectInput(m, msg)
		}
		if m.frame.FeatureSelectPending {
			return handleFeatureSelectInput(m, msg)
		}
		if m.inventoryPending {
			return handleInventoryInput(m, msg)
		}
		return handleNormalInput(m, msg)
	}
	return m, cmd
}

func (m *Model) moveCursor(newPos types.Pos) {
	if newPos.X < 0 || newPos.Y < 0 || newPos.X >= m.frame.Map.Width || newPos.Y >= m.frame.Map.Height {
		return
	}
	if m.selectedSpell != nil && m.frame.Map.World != nil {
		limit := m.selectedSpell.Spec.TargetingSpec.RangeNormal
		if limit > 0 {
			if playerPos, ok := m.cl.PlayerPos(); ok {
				if m.frame.Map.World.Distance(playerPos, newPos) > limit {
					return
				}
			}
		}
	}
	m.cursorPos = newPos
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
	h := m.height - 2
	w := m.width - 6
	sideW := w / 4
	mapW := w - sideW*2

	if m.frame != nil {
		m.rctx.frame = *m.frame
	}
	m.rctx.TilePickPending = m.tilePickPending
	m.rctx.CursorPos = m.cursorPos
	m.rctx.HighlightedTiles = nil
	if m.tilePickPending && m.selectedSpell != nil && m.frame.Map.World != nil {
		if playerPos, ok := m.cl.PlayerPos(); ok {
			tiles, _ := m.frame.Map.World.TilesInArea(playerPos, m.cursorPos, m.selectedSpell.Spec.TargetingSpec.AreaSpec)
			m.rctx.HighlightedTiles = make(map[types.Pos]struct{}, len(tiles))
			for _, t := range tiles {
				m.rctx.HighlightedTiles[t] = struct{}{}
			}
		}
	}

	body := lipgloss.JoinHorizontal(lipgloss.Top,
		renderSidebar(m.rctx, sideW, h),
		renderMap(m.rctx, mapW, h, m.camX, m.camY),
		renderLogs(m.rctx, sideW, h),
	)

	if m.frame != nil && m.frame.ReactionPending {
		var items []list.Item
		for _, o := range client.FeatureItems(m.frame.ReactionOptions) {
			items = append(items, o)
		}
		m.rctx.reactionsList.SetItems(items)
		modal := renderReactionsPicker(m.rctx, w/3, h/2)
		if m.reactSpellPick != nil {
			modal = renderReactSpellPicker(m.reactSpellPick, m.reactorSlots(), w/3, h/2)
		}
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
	if m.frame != nil && m.frame.SpellSelectPending {
		var items []list.Item
		for _, s := range m.frame.SpellOptions {
			items = append(items, s)
		}
		m.rctx.spellList.SetItems(items)
		modal := renderSpellPicker(m.rctx, w/3, h/2)
		body = PlaceOverlayCentered(m.width/2, m.height/2, modal, body)
	}
	if m.slotPickPending && m.selectedSpell != nil {
		modal := renderSlotPicker(m.selectedSpell, m.frame.CurrentActorFrame.SpellSlots, w/3, h/2)
		body = PlaceOverlayCentered(m.width/2, m.height/2, modal, body)
	}
	if m.frame != nil && m.frame.FeatureSelectPending {
		var items []list.Item
		for _, f := range m.frame.FeatureOptions {
			items = append(items, f)
		}
		m.rctx.featureList.SetItems(items)
		modal := renderFeaturePicker(m.rctx, w/3, h/2)
		body = PlaceOverlayCentered(m.width/2, m.height/2, modal, body)
	}
	if m.frame != nil && m.frame.PromptPending {
		modal := renderPrompt(m.rctx, w/3, h/2)
		body = PlaceOverlayCentered(m.width/2, m.height/2, modal, body)
	}
	if m.inventoryPending && m.frame != nil {
		var items []list.Item
		for _, a := range m.frame.Actors {
			if a.IsPlayerControlled {
				for _, inv := range a.Inventory {
					items = append(items, client.InventoryItem{InventoryItem: inv})
				}
				break
			}
		}
		m.rctx.inventoryList.SetItems(items)
		modal := renderInventoryPicker(m.rctx, w/3, h/2)
		body = PlaceOverlayCentered(m.width/2, m.height/2, modal, body)
	}
	m.v.Content = body
	return m.v
}
