package components

import (
	euimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	eb "github.com/hajimehoshi/ebiten/v2"
)

func NewPanelNineSlice(img *eb.Image) *euimage.NineSlice {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	return euimage.NewNineSlice(img, [3]int{16, w - 32, 16}, [3]int{16, h - 32, 16})
}

func NewPanel(ns *euimage.NineSlice, layout widget.Layouter, opts ...widget.ContainerOpt) *widget.Container {
	base := []widget.ContainerOpt{
		widget.ContainerOpts.BackgroundImage(ns),
		widget.ContainerOpts.Layout(layout),
	}
	return widget.NewContainer(append(base, opts...)...)
}
