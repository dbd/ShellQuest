package ebit

import (
	"image"
	"image/color"

	eb "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

func DrawSidebar(dst *eb.Image, paneRect image.Rectangle, face *text.GoTextFace, scale float64) {
	pad := int(8 * scale)
	lineH := int(20 * scale)
	x := paneRect.Min.X + pad
	y := paneRect.Min.Y + pad
	for i, line := range []string{"HP: 20/20", "Class: Wizard", "Round: 1"} {
		DrawText(dst, line, x, y+i*lineH, face, color.White)
	}
}
