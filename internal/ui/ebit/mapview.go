package ebit

import (
	"math"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

func renderMap(ctx RenderCtx) {
	ctx.mapImg.Clear()
	mw := ctx.mapImg.Bounds().Dx()
	mh := ctx.mapImg.Bounds().Dy()
	drawNineSlice(ctx.mapImg, ctx.borders, 0, 0, mw, mh, ctx.scale)
	if !ctx.hasFrame || ctx.frame.Map.World == nil {
		return
	}

	world := ctx.frame.Map.World
	ts := int(math.Round(float64(tileSize) * ctx.scale))
	cs := int(math.Round(float64(borderSlice) * ctx.scale))
	innerRight := mw - cs
	innerBottom := mh - cs

	for y := 0; y < world.Height; y++ {
		for x := 0; x < world.Width; x++ {
			px := cs + x*ts
			py := cs + y*ts
			if px+ts > innerRight || py+ts > innerBottom {
				continue
			}
			if world.IsOpaque(types.Pos{X: x, Y: y}) {
				drawTile(ctx.mapImg, ctx.sheet, tileWall, px, py, ctx.scale)
			} else {
				drawTile(ctx.mapImg, ctx.sheet, tileFloor, px, py, ctx.scale)
			}
		}
	}

	for y, row := range ctx.frame.Map.Glyphs {
		for x, g := range row {
			if g == '·' {
				continue
			}
			px := cs + x*ts
			py := cs + y*ts
			if px+ts > innerRight || py+ts > innerBottom {
				continue
			}
			switch g {
			case '@':
				drawTile(ctx.mapImg, ctx.sheet, tilePlayer, px, py, ctx.scale)
			case 'E':
				drawTile(ctx.mapImg, ctx.sheet, tileEnemy, px, py, ctx.scale)
			case 'x':
				drawTile(ctx.mapImg, ctx.sheet, tileDead, px, py, ctx.scale)
			}
		}
	}
}
