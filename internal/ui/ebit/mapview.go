package ebit

import (
	"image/color"
	"math"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func renderMap(ctx RenderCtx, camX, camY int) {
	ctx.mapImg.Clear()
	mw := ctx.mapImg.Bounds().Dx()
	mh := ctx.mapImg.Bounds().Dy()
	drawNineSlice(ctx.mapImg, ctx.borders, bordersDef, 0, 0, mw, mh, ctx.scale)
	if !ctx.hasFrame || ctx.frame.Map.World == nil {
		return
	}

	world := ctx.frame.Map.World
	ts := int(math.Round(float64(tileSize) * ctx.scale * tileZoom))
	cs := int(math.Round(float64(bordersDef.TopLeft.H) * ctx.scale))
	innerRight := mw - cs
	innerBottom := mh - cs

	// tile pass
	for y := 0; y < world.Height; y++ {
		vy := y - camY
		if vy < 0 {
			continue
		}
		for x := 0; x < world.Width; x++ {
			vx := x - camX
			if vx < 0 {
				continue
			}
			px := cs + vx*ts
			py := cs + vy*ts
			if px+ts > innerRight || py+ts > innerBottom {
				continue
			}
			switch {
			case !world.IsOpaque(types.Pos{X: x, Y: y}):
				drawSprite(ctx.mapImg, ctx.dungeonSheet, dungeonDef.Floor, px, py, ctx.scale*tileZoom)
			case !world.IsOpaque(types.Pos{X: x, Y: y + 1}):
				if !world.IsOpaque(types.Pos{X: x, Y: y - 1}) {
					drawSprite(ctx.mapImg, ctx.dungeonSheet, dungeonDef.WallHalf, px, py, ctx.scale*tileZoom)
				} else {
					drawSprite(ctx.mapImg, ctx.dungeonSheet, dungeonDef.Wall, px, py, ctx.scale*tileZoom)
				}
			default:
				drawSprite(ctx.mapImg, ctx.dungeonSheet, dungeonDef.WallTop, px, py, ctx.scale*tileZoom)
			}
		}
	}

	// glyph pass
	for y, row := range ctx.frame.Map.Glyphs {
		vy := y - camY
		if vy < 0 {
			continue
		}
		for x, g := range row {
			if g == '·' {
				continue
			}
			vx := x - camX
			if vx < 0 {
				continue
			}
			px := cs + vx*ts
			py := cs + vy*ts
			if px+ts > innerRight || py+ts > innerBottom {
				continue
			}
			switch g {
			case '@':
				drawSprite(ctx.mapImg, ctx.sheet, charsDef.Player, px, py, ctx.scale*tileZoom)
			case 'E':
				drawSprite(ctx.mapImg, ctx.sheet, charsDef.Enemy, px, py, ctx.scale*tileZoom)
			case 'x':
				drawSprite(ctx.mapImg, ctx.sheet, charsDef.Dead, px, py, ctx.scale*tileZoom)
			}
		}
	}

	// AoE highlight pass
	for pos, highlighted := range ctx.HighlightedTiles {
		if !highlighted {
			continue
		}
		vx := pos.X - camX
		vy := pos.Y - camY
		if vx < 0 || vy < 0 {
			continue
		}
		px := float32(cs + vx*ts)
		py := float32(cs + vy*ts)
		if int(px)+ts > innerRight || int(py)+ts > innerBottom {
			continue
		}
		vector.FillRect(ctx.mapImg, px, py, float32(ts), float32(ts),
			color.RGBA{R: 0x5F, G: 0xFF, B: 0xFF, A: 0x60}, true)
	}

	// cursor pass
	if ctx.TilePickPending {
		vx := ctx.CursorPos.X - camX
		vy := ctx.CursorPos.Y - camY
		if vx >= 0 && vy >= 0 {
			px := float32(cs + vx*ts)
			py := float32(cs + vy*ts)
			if int(px)+ts <= innerRight && int(py)+ts <= innerBottom {
				vector.FillRect(ctx.mapImg, px, py, float32(ts), float32(ts),
					color.RGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0x80}, true)
			}
		}
	}
}
