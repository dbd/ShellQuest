package ebit

import (
	"image"
	"math"

	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/domain/types"
	eb "github.com/hajimehoshi/ebiten/v2"
)

func renderMap(dst, sheet *eb.Image, frame *client.MapFrame, paneRect image.Rectangle, scale float64) {
	if frame == nil || frame.World == nil {
		return
	}
	world := frame.World
	ts := int(math.Round(float64(tileSize) * scale))

	// Pass 1: terrain
	for y := 0; y < world.Height; y++ {
		for x := 0; x < world.Width; x++ {
			px := paneRect.Min.X + x*ts
			py := paneRect.Min.Y + y*ts
			if px+ts > paneRect.Max.X || py+ts > paneRect.Max.Y {
				continue
			}
			if world.IsOpaque(types.Pos{X: x, Y: y}) {
				drawTile(dst, sheet, tileWall, px, py, scale)
			} else {
				drawTile(dst, sheet, tileFloor, px, py, scale)
			}
		}
	}

	// Pass 2: actors
	for y, row := range frame.Glyphs {
		for x, g := range row {
			if g == '·' {
				continue
			}
			px := paneRect.Min.X + x*ts
			py := paneRect.Min.Y + y*ts
			if px+ts > paneRect.Max.X || py+ts > paneRect.Max.Y {
				continue
			}
			switch g {
			case '@':
				drawTile(dst, sheet, tilePlayer, px, py, scale)
			case 'E':
				drawTile(dst, sheet, tileEnemy, px, py, scale)
			case 'x':
				drawTile(dst, sheet, tileDead, px, py, scale)
			}
		}
	}
}
