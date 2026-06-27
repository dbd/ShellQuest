package ebit

import (
	"bytes"
	"image/color"
	"math"

	eb "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

func loadFontFace(size float64) (*text.GoTextFace, error) {
	b, err := assetFS.ReadFile("assets/fonts/PixelifySans-Regular.ttf")
	if err != nil {
		return nil, err
	}
	src, err := text.NewGoTextFaceSource(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	return &text.GoTextFace{Source: src, Size: size}, nil
}

func drawText(dst *eb.Image, s string, x, y int, face *text.GoTextFace, clr color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(dst, s, face, op)
}

func renderLine(ctx RenderCtx, s string, clr color.Color, img *eb.Image, row int) int {
	cs := int(math.Round(float64(bordersDef.TopLeft.H) * ctx.scale))
	pad := cs + int(math.Round(4*ctx.scale))
	lineH := int(20 * ctx.scale)
	drawText(img, s, pad, pad+row*lineH, ctx.face, clr)
	return row + 1
}
