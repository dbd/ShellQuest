package tui

import (
	"time"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/lipgloss"
	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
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
	selectedSpell        *client.SpellItem
	selectedTargets      []types.ActorID
	targetPicksLeft      int
	tilePickPending      bool
	cursorPos            types.Pos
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
		if m.tilePickPending {
			switch msg.String() {
			case "w":
				m.moveCursor(types.Pos{X: m.cursorPos.X, Y: m.cursorPos.Y - 1})
			case "s":
				m.moveCursor(types.Pos{X: m.cursorPos.X, Y: m.cursorPos.Y + 1})
			case "a":
				m.moveCursor(types.Pos{X: m.cursorPos.X - 1, Y: m.cursorPos.Y})
			case "d":
				m.moveCursor(types.Pos{X: m.cursorPos.X + 1, Y: m.cursorPos.Y})
			case "enter":
				if m.selectedSpell != nil {
					err := m.cl.Cast(nil, m.cursorPos, m.selectedSpell.Key, m.selectedSpell.Spec.Level, m.selectedSpell.Spec.Cost, m.selectedSpell.ClassKey)
					if err != nil {
						m.frame.Log = append(m.frame.Log, trace.ErrorEvent("failed to cast", err))
					}
					m.selectedSpell = nil
				}
				m.tilePickPending = false
			case "q":
				m.selectedSpell = nil
				m.tilePickPending = false
			}
			return m, nil
		}
		if m.frame.TargetingPending {
			switch msg.String() {
			case "enter":
				if sel, ok := m.rctx.targetList.SelectedItem().(client.TargetItem); ok {
					if m.selectedSpell != nil {
						m.selectedTargets = append(m.selectedTargets, sel.ID)
						m.targetPicksLeft--
						if m.targetPicksLeft > 0 {
							m.rctx.TargetPicksLeft = m.targetPicksLeft
							return m, nil
						}
						err := m.cl.Cast(m.selectedTargets, types.Pos{}, m.selectedSpell.Key, m.selectedSpell.Spec.Level, m.selectedSpell.Spec.Cost, m.selectedSpell.ClassKey)
						if err != nil {
							m.frame.Log = append(m.frame.Log, trace.ErrorEvent("failed to cast", err))
						}
						m.selectedSpell = nil
						m.selectedTargets = nil
						m.targetPicksLeft = 0
						m.rctx.TargetPicksLeft = 0
					} else {
						m.sink.Emit(&trace.EventRaw{Name: "sending attack intent",
							Fields: map[string]any{"target": sel.ID}})
						err := m.cl.Attack(sel.ID)
						if err != nil {
							m.frame.Log = append(m.frame.Log, trace.ErrorEvent("Failed to attack", err))
						}
					}
				}
				return m, nil
			case "q":
				m.frame.TargetingPending = false
				m.selectedSpell = nil
				m.selectedTargets = nil
				m.targetPicksLeft = 0
				m.rctx.TargetPicksLeft = 0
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
					m.frame.SpellSelectPending = false
					m.frame.SpellOptions = nil
					switch sel.Spec.TargetingSpec.Mode {
					case targeting.TargetArea:
						if sel.Spec.TargetingSpec.AreaSpec.CasterOrigin {
							pos, _ := m.cl.PlayerPos()
							err := m.cl.Cast(nil, pos, sel.Key, sel.Spec.Level, sel.Spec.Cost, sel.ClassKey)
							if err != nil {
								m.frame.Log = append(m.frame.Log, trace.ErrorEvent("failed to cast", err))
							}
						} else {
							sp := sel
							m.selectedSpell = &sp
							pos, _ := m.cl.PlayerPos()
							m.cursorPos = pos
							m.tilePickPending = true
						}
					default:
						targets := m.cl.ValidTargets(sel.Spec.TargetingSpec)
						if len(targets) == 0 {
							m.frame.Log = append(m.frame.Log, trace.ErrorEvent("no valid targets", nil))
							return m, nil
						}
						sp := sel
						m.selectedSpell = &sp
						m.selectedTargets = nil
						picksNeeded := sel.Spec.Scaling.TargetPerLevel[sel.Spec.Level]
						if picksNeeded == 0 {
							picksNeeded = 1
						}
						m.targetPicksLeft = picksNeeded
						m.rctx.TargetPicksLeft = picksNeeded
						m.frame.TargetingOptions = targets
						m.frame.TargetingPending = true
					}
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
			if !rules.HasAttack(caf) {
				m.frame.Log = append(m.frame.Log, trace.ErrorEvent("cannot attack", nil))
			} else if targets := m.cl.ValidTargets(caf.Weapon.TargetSpec); len(targets) == 0 {
				m.frame.Log = append(m.frame.Log, trace.ErrorEvent("no targets", nil))
			} else {
				m.frame.TargetingOptions = targets
				m.frame.TargetingPending = true
			}
		case "C":
			spells := m.cl.ValidSpells()
			if len(spells) == 0 {
				m.frame.Log = append(m.frame.Log, trace.ErrorEvent("no spells available", nil))
			} else {
				m.frame.SpellOptions = spells
				m.frame.SpellSelectPending = true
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
	// borders at top and bottom
	h := m.height - 2
	// borders between the elements
	w := m.width - 6
	sideW := w / 4
	mapW := w - sideW*2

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
	if m.frame != nil && m.frame.SpellSelectPending {
		var items []list.Item
		for _, s := range m.frame.SpellOptions {
			items = append(items, s)
		}
		m.rctx.spellList.SetItems(items)
		modal := renderSpellPicker(m.rctx, w/3, h/2)
		body = PlaceOverlayCentered(m.width/2, m.height/2, modal, body)
	}
	if m.frame != nil && m.frame.RerollPending {
		modal := renderRerollPrompt(m.rctx, w/3, h/2)
		body = PlaceOverlayCentered(m.width/2, m.height/2, modal, body)
	}
	m.v.Content = body
	return m.v
}
