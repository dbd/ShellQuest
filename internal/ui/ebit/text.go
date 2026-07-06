package ebit

import (
	"bytes"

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
