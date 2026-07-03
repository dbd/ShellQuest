package ebit

import (
	"bytes"
	"image/color"
	"math"

	"github.com/dbd/ShellQuest/internal/ui/ebit/components"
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

func renderLine(ctx RenderCtx, s string, clr color.Color, img *eb.Image, row int) int {
	cs := int(math.Round(float64(bordersDef.TopLeft.H) * ctx.scale))
	pad := cs + int(math.Round(4*ctx.scale))
	lineH := int(20 * ctx.scale)
	components.DrawText(img, s, pad, pad+row*lineH, ctx.face, clr)
	return row + 1
}
