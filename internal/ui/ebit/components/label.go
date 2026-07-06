package components

import (
	"image/color"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

func NewLabel(s string, face *text.GoTextFace, clr color.Color, opts ...widget.LabelOpt) *widget.Label {
	var f text.Face = face
	base := []widget.LabelOpt{
		widget.LabelOpts.Text(s, &f, &widget.LabelColor{Idle: clr}),
	}
	return widget.NewLabel(append(base, opts...)...)
}
