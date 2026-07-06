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

// SetLabelColor changes a label's idle text color after construction.
func SetLabelColor(l *widget.Label, clr color.Color) {
	widget.LabelOpts.LabelColor(&widget.LabelColor{Idle: clr})(l)
}

// SetLabelVisible shows or hides a label without removing it from its
// parent container, so a fixed-size pool of labels can be reused as the
// number of visible rows changes frame to frame.
func SetLabelVisible(l *widget.Label, visible bool) {
	v := widget.Visibility_Show
	if !visible {
		v = widget.Visibility_Hide
	}
	l.GetWidget().SetVisibility(v)
}
