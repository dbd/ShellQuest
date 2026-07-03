package components

import (
	"image/color"
	"math"

	"github.com/dbd/ShellQuest/internal/ui/ebit/sprite"
	eb "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

func DrawText(dst *eb.Image, s string, x, y int, face *text.GoTextFace, clr color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(dst, s, face, op)
}

func DrawIconText(dst, sheet *eb.Image, icon sprite.Sprite, s string, x, y, iconH int, face *text.GoTextFace, clr color.Color) {
	iconScale := float64(iconH) / float64(icon.W)
	iconPx := int(math.Round(float64(icon.W) * iconScale))
	DrawSprite(dst, sheet, icon, x, y, iconScale)
	DrawText(dst, s, x+iconPx+4, y, face, clr)
}

func DrawSprite(dst, sheet *eb.Image, s sprite.Sprite, px, py int, scale float64) {
	sub := sheet.SubImage(s.Rect()).(*eb.Image)
	op := &eb.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(px), float64(py))
	dst.DrawImage(sub, op)
}

func DrawNineSlice(dst, sheet *eb.Image, ns sprite.NineSliceSheet, x, y, w, h int, scale float64) {
	cw := int(math.Round(float64(ns.TopLeft.W) * scale))
	ch := int(math.Round(float64(ns.TopLeft.H) * scale))

	blit := func(s sprite.Sprite, dx, dy, dw, dh int) {
		if dw <= 0 || dh <= 0 {
			return
		}
		src := sheet.SubImage(s.Rect()).(*eb.Image)
		op := &eb.DrawImageOptions{}
		op.GeoM.Scale(float64(dw)/float64(s.W), float64(dh)/float64(s.H))
		op.GeoM.Translate(float64(x+dx), float64(y+dy))
		dst.DrawImage(src, op)
	}

	blit(ns.Center, cw, ch, w-2*cw, h-2*ch)
	blit(ns.TopLeft, 0, 0, cw, ch)
	blit(ns.TopRight, w-cw, 0, cw, ch)
	blit(ns.BottomLeft, 0, h-ch, cw, ch)
	blit(ns.BottomRight, w-cw, h-ch, cw, ch)
	blit(ns.Top, cw, 0, w-2*cw, ch)
	blit(ns.Bottom, cw, h-ch, w-2*cw, ch)
	blit(ns.Left, 0, ch, cw, h-2*ch)
	blit(ns.Right, w-cw, ch, cw, h-2*ch)
}
