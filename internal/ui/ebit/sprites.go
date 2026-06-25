package ebit

import (
	"image"
	_ "image/png"
	"math"

	eb "github.com/hajimehoshi/ebiten/v2"
)

type tileID int

const (
	tileFloor  tileID = 0
	tileWall   tileID = 1
	tilePlayer tileID = 2
	tileEnemy  tileID = 3
	tileDead   tileID = 4
)

const borderSlice = 16

func loadSheet() (*eb.Image, error) {
	f, err := assetFS.Open("assets/sprites/sprites.png")
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	return eb.NewImageFromImage(img), f.Close()
}

func loadBorders() (*eb.Image, error) {
	f, err := assetFS.Open("assets/sprites/borders.png")
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	return eb.NewImageFromImage(img), f.Close()
}

func loadDungeon() (*eb.Image, error) {
	f, err := assetFS.Open("assets/sprites/dungeon.png")
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	return eb.NewImageFromImage(img), f.Close()
}

func drawTile(dst, sheet *eb.Image, id tileID, px, py int, scale float64) {
	x0 := int(id) * tileSize
	sub := sheet.SubImage(image.Rect(x0, 0, x0+tileSize, tileSize)).(*eb.Image)
	op := &eb.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(px), float64(py))
	dst.DrawImage(sub, op)
}

func drawDungeonTile(dst, sheet *eb.Image, id tileID, px, py int, scale float64) {
	col := int(id) % 4
	row := int(id) / 4
	x0 := col * tileSize
	y0 := row * tileSize
	sub := sheet.SubImage(image.Rect(x0, y0, x0+tileSize, y0+tileSize)).(*eb.Image)
	op := &eb.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(px), float64(py))
	dst.DrawImage(sub, op)
}

const (
	dungeonWall0    tileID = 0  // 0000 isolated
	dungeonWallN    tileID = 1  // 0001
	dungeonWallE    tileID = 2  // 0010
	dungeonWallNE   tileID = 3  // 0011
	dungeonWallS    tileID = 4  // 0100
	dungeonWallNS   tileID = 5  // 0101 vertical
	dungeonWallES   tileID = 6  // 0110
	dungeonWallNES  tileID = 7  // 0111
	dungeonWallW    tileID = 8  // 1000
	dungeonWallNW   tileID = 9  // 1001
	dungeonWallEW   tileID = 10 // 1010 horizontal
	dungeonWallNEW  tileID = 11 // 1011
	dungeonWallSW   tileID = 12 // 1100
	dungeonWallNSW  tileID = 13 // 1101
	dungeonWallESW  tileID = 14 // 1110
	dungeonWallNESW tileID = 15 // 1111 cross
)

// drawNineSlice draws a 9-slice border using a 48x48 sprite sheet (3x3 grid of 16x16 slices).
// The center slice fills the panel background.
func drawNineSlice(dst, borders *eb.Image, x, y, w, h int, scale float64) {
	cs := int(math.Round(float64(borderSlice) * scale))
	s := borderSlice

	blit := func(sx, sy, sw, sh, dx, dy, dw, dh int) {
		if dw <= 0 || dh <= 0 {
			return
		}
		src := borders.SubImage(image.Rect(sx, sy, sx+sw, sy+sh)).(*eb.Image)
		op := &eb.DrawImageOptions{}
		op.GeoM.Scale(float64(dw)/float64(sw), float64(dh)/float64(sh))
		op.GeoM.Translate(float64(x+dx), float64(y+dy))
		dst.DrawImage(src, op)
	}

	// center
	blit(s, s, s, s, cs, cs, w-2*cs, h-2*cs)
	// top-left, top-right, bottom-left, bottom-right corners
	blit(0, 0, s, s, 0, 0, cs, cs)
	blit(s*2, 0, s, s, w-cs, 0, cs, cs)
	blit(0, s*2, s, s, 0, h-cs, cs, cs)
	blit(s*2, s*2, s, s, w-cs, h-cs, cs, cs)
	// top, bottom, left, right edges
	blit(s, 0, s, s, cs, 0, w-2*cs, cs)
	blit(s, s*2, s, s, cs, h-cs, w-2*cs, cs)
	blit(0, s, s, s, 0, cs, cs, h-2*cs)
	blit(s*2, s, s, s, w-cs, cs, cs, h-2*cs)
}
