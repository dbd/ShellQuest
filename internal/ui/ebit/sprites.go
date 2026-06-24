package ebit

import (
	"image"
	_ "image/png"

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

func drawTile(dst, sheet *eb.Image, id tileID, px, py int, scale float64) {
	x0 := int(id) * tileSize
	sub := sheet.SubImage(image.Rect(x0, 0, x0+tileSize, tileSize)).(*eb.Image)
	op := &eb.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(px), float64(py))
	dst.DrawImage(sub, op)
}
