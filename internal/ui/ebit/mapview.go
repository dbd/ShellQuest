package ebit

import (
	"math"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

func renderMap(ctx RenderCtx) {
	ctx.mapImg.Clear()
	if !ctx.hasFrame || ctx.frame.Map.World == nil {
		return
	}

	world := ctx.frame.Map.World
	ts := int(math.Round(float64(tileSize) * ctx.scale))
	w := ctx.mapImg.Bounds().Dx()
	h := ctx.mapImg.Bounds().Dy()

	for y := 0; y < world.Height; y++ {
		for x := 0; x < world.Width; x++ {
			px := x * ts
			py := y * ts
			if px+ts > w || py+ts > h {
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
			px := x * ts
			py := y * ts
			if px+ts > w || py+ts > h {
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
