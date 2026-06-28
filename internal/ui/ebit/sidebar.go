package ebit

import (
	"fmt"
	"image/color"
	"math"

	"github.com/dbd/ShellQuest/internal/client"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func renderStatLine(ctx RenderCtx, xStart int, icon Sprite, label string, value int, row int) {
	lineH := int(20 * ctx.scale)
	y := int(math.Round(float64(bordersDef.TopLeft.H)*ctx.scale)) + int(math.Round(4*ctx.scale)) + row*lineH
	drawIconText(ctx.sidebarImg, ctx.stats, icon, fmt.Sprintf("%s %d", label, value), xStart, y, lineH, ctx.face, colorBackground)
}

func renderStatPair(ctx RenderCtx, icon0 Sprite, label0 string, val0 int, icon1 Sprite, label1 string, val1 int, row int) int {
	cs := int(math.Round(float64(bordersDef.TopLeft.H) * ctx.scale))
	pad := cs + int(math.Round(4*ctx.scale))
	colW := (ctx.sidebarImg.Bounds().Dx() - 2*pad) / 2
	renderStatLine(ctx, pad, icon0, label0, val0, row)
	renderStatLine(ctx, pad+colW, icon1, label1, val1, row)
	return row + 1
}

func renderPlayerStats(ctx RenderCtx, a client.ActorFrame) int {
	row := renderLine(ctx, a.Name, colorBackground, ctx.sidebarImg, 0)
	vector.FillRect(ctx.sidebarImg, 20, 40, 200, 2, color.RGBA{218, 200, 182, 255}, true)
	for _, c := range a.Classes {
		row = renderLine(ctx, fmt.Sprintf("  %s %d", c.Name, c.Level), colorBackground, ctx.sidebarImg, row)
	}
	row = renderStatPair(ctx, statsDef.Str, "STR", a.Stats.Str, statsDef.Dex, "DEX", a.Stats.Dex, row)
	row = renderStatPair(ctx, statsDef.Con, "CON", a.Stats.Con, statsDef.Int, "INT", a.Stats.Int, row)
	row = renderStatPair(ctx, statsDef.Wis, "WIS", a.Stats.Wis, statsDef.Cha, "CHA", a.Stats.Cha, row)

	row = renderLine(ctx, fmt.Sprintf("HP: %d/%d", a.HP, a.MaxHP), colorBackground, ctx.sidebarImg, row)
	if a.Weapon.Name != "" {
		row = renderLine(ctx, fmt.Sprintf("Weapon: %s", a.Weapon.Name), colorBackground, ctx.sidebarImg, row)
	}
	return row
}

func renderSidebar(ctx RenderCtx) {
	ctx.sidebarImg.Clear()
	w := ctx.sidebarImg.Bounds().Dx()
	h := ctx.sidebarImg.Bounds().Dy()
	drawNineSlice(ctx.sidebarImg, ctx.borders, bordersDef, 0, 0, w, h, ctx.scale)
	cs := int(math.Round(float64(bordersDef.TopLeft.H) * ctx.scale))
	pad := cs + int(math.Round(4*ctx.scale))
	lineH := int(20 * ctx.scale)
	x := pad
	baseY := pad

	if !ctx.hasFrame {
		drawText(ctx.sidebarImg, "Loading...", x, baseY, ctx.face, colorLightGrey)
		return
	}

	row := 0
	line := func(s string, clr color.Color) {
		drawText(ctx.sidebarImg, s, x, baseY+row*lineH, ctx.face, clr)
		row++
	}

	for _, a := range ctx.frame.Actors {
		if a.IsPlayerControlled {
			row = renderPlayerStats(ctx, a)
			break
		}
	}

	line("", colorWhite)
	line(fmt.Sprintf("Mode:  %s", ctx.frame.Mode), colorCyan)
	line(fmt.Sprintf("Round: %d", ctx.frame.Round), colorCyan)
	line("", colorWhite)

	for _, a := range ctx.frame.Actors {
		if a.ID() == ctx.frame.CurrentActorFrame.ID() {
			line(fmt.Sprintf("> %s %d/%d", a.Name, a.HP, a.MaxHP), colorCyan)
		} else {
			line(fmt.Sprintf("  %s %d/%d", a.Name, a.HP, a.MaxHP), hpColor(a.HP, a.MaxHP))
		}
	}
}
