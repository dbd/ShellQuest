package ebit

import (
	"fmt"
	"image"
	"image/color"

	"github.com/dbd/ShellQuest/internal/client"
	eb "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

func renderSidebar(dst *eb.Image, frame *client.Frame, paneRect image.Rectangle, face *text.GoTextFace, scale float64) {
	pad := int(8 * scale)
	lineH := int(20 * scale)
	x := paneRect.Min.X + pad
	baseY := paneRect.Min.Y + pad

	if frame == nil {
		drawText(dst, "Loading...", x, baseY, face, colorLightGrey)
		return
	}

	row := 0
	line := func(s string, clr color.Color) {
		drawText(dst, s, x, baseY+row*lineH, face, clr)
		row++
	}

	for _, a := range frame.Actors {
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
	line(fmt.Sprintf("Mode:  %s", frame.Mode), colorCyan)
	line(fmt.Sprintf("Round: %d", frame.Round), colorCyan)
	line("", colorWhite)

	for _, a := range frame.Actors {
		if a.ID() == frame.CurrentActorFrame.ID() {
			line(fmt.Sprintf("> %s %d/%d", a.Name, a.HP, a.MaxHP), colorCyan)
		} else {
			line(fmt.Sprintf("  %s %d/%d", a.Name, a.HP, a.MaxHP), hpColor(a.HP, a.MaxHP))
		}
	}
}
