package ebit

import (
	"image"
	"image/color"

	eb "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

func DrawLogs(dst *eb.Image, paneRect image.Rectangle, face *text.GoTextFace, scale float64) {
	pad := int(8 * scale)
	lineH := int(20 * scale)
	x := paneRect.Min.X + pad
	y := paneRect.Min.Y + pad
	for i, line := range []string{"Combat started.", "Bobert attacks Gorwin."} {
		DrawText(dst, line, x, y+i*lineH, face, color.White)
	}
}
