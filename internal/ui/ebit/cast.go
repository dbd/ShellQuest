package ebit

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
	"github.com/dbd/ShellQuest/internal/ui/ebit/components"
	"github.com/ebitenui/ebitenui/widget"
	eb "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

func (g *Game) openSpellPicker() {
	spells := g.cl.ValidSpells()
	if len(spells) == 0 {
		g.sink.Emit(&trace.EventRaw{Lvl: trace.Error, Name: "no spells available"})
		return
	}
	var f text.Face = g.rctx.face
	entries := make([]any, len(spells))
	for i := range spells {
		// entries are *SpellItem, not SpellItem: SpellSpec embeds a map
		// (Tags) and a slice (DamageDice), so the value type isn't
		// comparable and widget.List's dedup pass panics on it.
		entries[i] = &spells[i]
	}
	list := widget.NewList(
		widget.ListOpts.Entries(entries),
		widget.ListOpts.EntryFontFace(&f),
		widget.ListOpts.EntryColor(listEntryColor),
		widget.ListOpts.ScrollContainerImage(listScrollContainerImage),
		widget.ListOpts.SliderParams(listSliderParams),
		widget.ListOpts.EntryLabelFunc(func(e any) string {
			return e.(*client.SpellItem).Title()
		}),
		widget.ListOpts.EntrySelectedHandler(func(args *widget.ListEntrySelectedEventArgs) {
			g.onSpellSelected(*args.Entry.(*client.SpellItem))
		}),
	)
	g.spellWindow, _ = components.NewHeaderedPopup(g.rctx.panelNS, g.rctx.face, colorWhite, "Select a spell:", list,
		int(ScreenWidth*g.rctx.scale), int(ScreenHeight*g.rctx.scale))
	g.ui.AddWindow(g.spellWindow)
}

func (g *Game) onSpellSelected(s client.SpellItem) {
	g.selectedSpell = &s
	g.spellWindow.Close()
	g.spellWindow = nil
	g.rctx.frame.SpellSelectPending = false
	if s.Spec.Level == 0 {
		g.proceedAfterSlotPick(0)
	} else {
		g.openSlotPicker()
	}
}

func (g *Game) handleSpellSelectInput() error {
	if inpututil.IsKeyJustPressed(eb.KeyEscape) || inpututil.IsKeyJustPressed(eb.KeyQ) {
		g.spellWindow.Close()
		g.spellWindow = nil
		g.rctx.frame.SpellSelectPending = false
	}
	return nil
}

func (g *Game) openSlotPicker() {
	slots := g.rctx.frame.CurrentActorFrame.SpellSlots
	var levels []int
	for lvl := g.selectedSpell.Spec.Level; lvl <= 9; lvl++ {
		if slots[lvl] > 0 {
			levels = append(levels, lvl)
		}
	}
	var f text.Face = g.rctx.face
	entries := make([]any, len(levels))
	for i, lvl := range levels {
		entries[i] = lvl
	}
	list := widget.NewList(
		widget.ListOpts.Entries(entries),
		widget.ListOpts.EntryFontFace(&f),
		widget.ListOpts.EntryColor(listEntryColor),
		widget.ListOpts.ScrollContainerImage(listScrollContainerImage),
		widget.ListOpts.SliderParams(listSliderParams),
		widget.ListOpts.EntryLabelFunc(func(e any) string {
			lvl := e.(int)
			return fmt.Sprintf("Level %d (%d remaining)", lvl, slots[lvl])
		}),
		widget.ListOpts.EntrySelectedHandler(func(args *widget.ListEntrySelectedEventArgs) {
			g.onSlotSelected(args.Entry.(int))
		}),
	)
	g.slotWindow, _ = components.NewHeaderedPopup(g.rctx.panelNS, g.rctx.face, colorWhite, "Cast at slot level:", list,
		int(ScreenWidth*g.rctx.scale), int(ScreenHeight*g.rctx.scale))
	g.ui.AddWindow(g.slotWindow)
	g.slotPickPending = true
}

func (g *Game) onSlotSelected(level int) {
	g.slotWindow.Close()
	g.slotWindow = nil
	g.slotPickPending = false
	g.proceedAfterSlotPick(level)
}

func (g *Game) handleSlotPickInput() error {
	if inpututil.IsKeyJustPressed(eb.KeyEscape) || inpututil.IsKeyJustPressed(eb.KeyQ) {
		g.slotWindow.Close()
		g.slotWindow = nil
		g.slotPickPending = false
		g.selectedSpell = nil
	}
	return nil
}

// proceedAfterSlotPick transitions to targeting or tile pick (area) or casts
// immediately (caster-origin area), using the chosen slot level.
func (g *Game) proceedAfterSlotPick(level int) {
	g.selectedSlotLevel = level
	sel := g.selectedSpell
	if sel.Spec.TargetingSpec.Mode == targeting.TargetArea {
		pos, _ := g.cl.PlayerPos()
		if sel.Spec.TargetingSpec.AreaSpec.CasterOrigin {
			if err := g.cl.Cast(nil, pos, sel.Key, level, sel.Spec.Cost, sel.ClassKey); err != nil {
				g.sink.Emit(&trace.EventRaw{Lvl: trace.Error, Name: err.Error()})
			}
			g.selectedSpell = nil
		} else {
			g.cursorPos = pos
			g.tilePickPending = true
		}
		return
	}

	targets := g.cl.ValidTargets(sel.Spec.TargetingSpec)
	if len(targets) == 0 {
		g.sink.Emit(&trace.EventRaw{Lvl: trace.Error, Name: "no valid targets"})
		g.selectedSpell = nil
		return
	}
	g.selectedTargets = nil
	picksNeeded := sel.Spec.Scaling.TargetPerLevel[level]
	if picksNeeded == 0 {
		picksNeeded = 1
	}
	g.targetPicksLeft = picksNeeded
	g.rctx.frame.TargetingPending = true
	g.openTargetPicker(targets, fmt.Sprintf("Select a target (%d remaining):", picksNeeded))
}

func (g *Game) handleTilePickInput() error {
	if inpututil.IsKeyJustPressed(eb.KeyEscape) || inpututil.IsKeyJustPressed(eb.KeyQ) {
		g.selectedSpell = nil
		g.tilePickPending = false
		return nil
	}

	var dx, dy int
	if inpututil.IsKeyJustPressed(eb.KeyW) || inpututil.IsKeyJustPressed(eb.KeyArrowUp) {
		dy = -1
	}
	if inpututil.IsKeyJustPressed(eb.KeyS) || inpututil.IsKeyJustPressed(eb.KeyArrowDown) {
		dy = 1
	}
	if inpututil.IsKeyJustPressed(eb.KeyA) || inpututil.IsKeyJustPressed(eb.KeyArrowLeft) {
		dx = -1
	}
	if inpututil.IsKeyJustPressed(eb.KeyD) || inpututil.IsKeyJustPressed(eb.KeyArrowRight) {
		dx = 1
	}
	if dx != 0 || dy != 0 {
		g.moveCursor(types.Pos{X: g.cursorPos.X + dx, Y: g.cursorPos.Y + dy})
	}

	if inpututil.IsKeyJustPressed(eb.KeyEnter) {
		sel := g.selectedSpell
		if err := g.cl.Cast(nil, g.cursorPos, sel.Key, g.selectedSlotLevel, sel.Spec.Cost, sel.ClassKey); err != nil {
			g.sink.Emit(&trace.EventRaw{Lvl: trace.Error, Name: err.Error()})
		}
		g.selectedSpell = nil
		g.tilePickPending = false
	}
	return nil
}

func (g *Game) moveCursor(newPos types.Pos) {
	frame := g.rctx.frame
	if newPos.X < 0 || newPos.Y < 0 || newPos.X >= frame.Map.Width || newPos.Y >= frame.Map.Height {
		return
	}
	if g.selectedSpell != nil && frame.Map.World != nil {
		limit := g.selectedSpell.Spec.TargetingSpec.RangeNormal
		if limit > 0 {
			if playerPos, ok := g.cl.PlayerPos(); ok && frame.Map.World.Distance(playerPos, newPos) > limit {
				return
			}
		}
	}
	g.cursorPos = newPos
}
