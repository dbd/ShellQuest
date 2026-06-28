package ebit

import (
	"fmt"
	"image/color"
	"math"

	"github.com/dbd/ShellQuest/internal/client"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func renderStatLine(ctx RenderCtx, icon Sprite, label string, value int, row int) int {
	cs := int(math.Round(float64(bordersDef.TopLeft.H) * ctx.scale))
	pad := cs + int(math.Round(4*ctx.scale))
	lineH := int(20 * ctx.scale)
	iconScale := float64(lineH) / float64(icon.W)
	iconPx := int(math.Round(float64(icon.W) * iconScale))
	y := pad + row*lineH
	drawSprite(ctx.sidebarImg, ctx.stats, icon, pad, y, iconScale)
	drawText(ctx.sidebarImg, fmt.Sprintf("%s %d", label, value), pad+iconPx+int(math.Round(4*ctx.scale)), y, ctx.face, colorBackground)
	return row + 1
}

func renderPlayerStats(ctx RenderCtx, a client.ActorFrame) int {
	row := renderLine(ctx, a.Name, colorBackground, ctx.sidebarImg, 0)
	vector.FillRect(ctx.sidebarImg, 20, 40, 200, 2, color.RGBA{218, 200, 182, 255}, true)
	for _, c := range a.Classes {
		row = renderLine(ctx, fmt.Sprintf("  %s %d", c.Name, c.Level), colorBackground, ctx.sidebarImg, row)
	}
	row = renderStatLine(ctx, statsDef.Str, "STR", a.Stats.Str, row)
	row = renderStatLine(ctx, statsDef.Dex, "DEX", a.Stats.Dex, row)
	row = renderStatLine(ctx, statsDef.Con, "CON", a.Stats.Con, row)
	row = renderStatLine(ctx, statsDef.Int, "INT", a.Stats.Int, row)
	row = renderStatLine(ctx, statsDef.Wis, "WIS", a.Stats.Wis, row)
	row = renderStatLine(ctx, statsDef.Cha, "CHA", a.Stats.Cha, row)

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
