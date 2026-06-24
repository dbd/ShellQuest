package ebit

import (
	"image"
	_ "image/png"

	eb "github.com/hajimehoshi/ebiten/v2"
)

type TileID int

const (
	TileFloor  TileID = 0
	TileWall   TileID = 1
	TilePlayer TileID = 2
	TileEnemy  TileID = 3
	TileDead   TileID = 4
)

func loadSheet() (*eb.Image, error) {
	f, err := assetFS.Open("assets/sprites/sprites.png")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	return eb.NewImageFromImage(img), nil
}

func DrawTile(dst, sheet *eb.Image, id TileID, px, py int, scale float64) {
	x0 := int(id) * TileSize
	sub := sheet.SubImage(image.Rect(x0, 0, x0+TileSize, TileSize)).(*eb.Image)
	op := &eb.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(px), float64(py))
	dst.DrawImage(sub, op)
}
