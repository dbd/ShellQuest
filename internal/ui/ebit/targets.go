package ebit

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
	"github.com/dbd/ShellQuest/internal/ui/ebit/components"
	"github.com/ebitenui/ebitenui/widget"
	eb "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

func (g *Game) openAttackPicker() {
	caf := g.cl.CurrentActorFrame()
	if !rules.HasAttack(caf) {
		g.sink.Emit(&trace.EventRaw{Lvl: trace.Error, Name: "cannot attack"})
		return
	}
	targets := g.cl.ValidTargets(caf.Weapon.TargetSpec)
	if len(targets) == 0 {
		g.sink.Emit(&trace.EventRaw{Lvl: trace.Error, Name: "no targets"})
		return
	}
	g.openTargetPicker(targets, "Select a target:")
}

func (g *Game) openTargetPicker(targets []client.TargetItem, header string) {
	var f text.Face = g.rctx.face
	entries := make([]any, len(targets))
	for i, t := range targets {
		entries[i] = t
	}
	list := widget.NewList(
		widget.ListOpts.Entries(entries),
		widget.ListOpts.EntryFontFace(&f),
		widget.ListOpts.EntryLabelFunc(func(e any) string {
			t := e.(client.TargetItem)
			return fmt.Sprintf("%s (%d ft.)", t.Name, t.Distance.Feet())
		}),
		widget.ListOpts.EntrySelectedHandler(func(args *widget.ListEntrySelectedEventArgs) {
			g.onTargetSelected(args.Entry.(client.TargetItem))
		}),
	)
	g.targetWindow = components.NewHeaderedPopup(g.rctx.panelNS, g.rctx.face, colorWhite, header, list,
		int(ScreenWidth*g.rctx.scale), int(ScreenHeight*g.rctx.scale))
	g.ui.AddWindow(g.targetWindow)
}

func (g *Game) onTargetSelected(t client.TargetItem) {
	if g.selectedSpell != nil {
		sel := g.selectedSpell
		g.selectedTargets = append(g.selectedTargets, t.ID)
		g.targetPicksLeft--
		if g.targetPicksLeft > 0 {
			return
		}
		if err := g.cl.Cast(g.selectedTargets, types.Pos{}, sel.Key, g.selectedSlotLevel, sel.Spec.Cost, sel.ClassKey); err != nil {
			g.sink.Emit(&trace.EventRaw{Lvl: trace.Error, Name: err.Error()})
		}
		g.selectedSpell = nil
		g.selectedTargets = nil
	} else {
		if err := g.cl.Attack(t.ID); err != nil {
			g.sink.Emit(&trace.EventRaw{Lvl: trace.Error, Name: err.Error()})
		}
	}
	g.targetWindow.Close()
	g.targetWindow = nil
	g.rctx.frame.TargetingPending = false
}

func (g *Game) handleTargetingInput() error {
	if inpututil.IsKeyJustPressed(eb.KeyEscape) || inpututil.IsKeyJustPressed(eb.KeyQ) {
		g.targetWindow.Close()
		g.targetWindow = nil
		g.rctx.frame.TargetingPending = false
		g.selectedSpell = nil
		g.selectedTargets = nil
		g.targetPicksLeft = 0
	}
	return nil
}
