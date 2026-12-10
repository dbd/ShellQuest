package tui

import (
	"errors"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

func handleNormalInput(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "i":
		m.inventoryPending = true
		return m, nil
	}
	if !m.frame.NeedsInput {
		return m, nil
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
		if opt, ok := caf.Option(types.OptionAttack); !ok {
			m.frame.Log = append(m.frame.Log, trace.ErrorEvent("cannot attack", nil))
		} else if !opt.Available() {
			m.frame.Log = append(m.frame.Log, trace.ErrorEvent("cannot attack", errors.New(opt.Unavailable)))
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
	case "F":
		caf := m.cl.CurrentActorFrame()
		if features := caf.Options(types.OptionActivate); len(features) == 0 {
			m.frame.Log = append(m.frame.Log, trace.ErrorEvent("no features available", nil))
		} else {
			m.frame.FeatureOptions = client.FeatureItems(features)
			m.frame.FeatureSelectPending = true
		}
	case ".":
		err := m.cl.EndTurn()
		if err != nil {
			m.frame.Log = append(m.frame.Log, trace.ErrorEvent("Failed to end turn", err))
		}
	}
	return m, nil
}
