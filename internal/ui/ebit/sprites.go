package ebit

import (
	"image"
	_ "image/png"

	eb "github.com/hajimehoshi/ebiten/v2"
)

func loadSheet(path string) (*eb.Image, error) {
	f, err := assetFS.Open(path)
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	return eb.NewImageFromImage(img), f.Close()
}
