package ebit

import (
	"fmt"
	"image/color"
	"math"
)

func renderSidebar(ctx RenderCtx) {
	ctx.sidebarImg.Clear()
	w := ctx.sidebarImg.Bounds().Dx()
	h := ctx.sidebarImg.Bounds().Dy()
	drawNineSlice(ctx.sidebarImg, ctx.borders, 0, 0, w, h, ctx.scale)
	cs := int(math.Round(float64(borderSlice) * ctx.scale))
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
			line(a.Name, colorGreen)
			for _, c := range a.Classes {
				line(fmt.Sprintf("  %s %d", c.Name, c.Level), colorWhite)
			}
			line(fmt.Sprintf("HP: %d/%d", a.HP, a.MaxHP), hpColor(a.HP, a.MaxHP))
			if a.Weapon.Name != "" {
				line(fmt.Sprintf("Weapon: %s", a.Weapon.Name), colorWhite)
			}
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
