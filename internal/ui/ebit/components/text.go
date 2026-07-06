package components

import (
	"image/color"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// NewText builds a bare widget.Text row, for widgets whose content is
// mutated after construction. Unlike widget.Label — which only copies its
// wrapper .Label field into its internal Text.Label during Render — a
// Text's own .Label field is what layout measures, so a change here takes
// effect immediately instead of one frame late.
func NewText(face *text.GoTextFace, clr color.Color, opts ...widget.TextOpt) *widget.Text {
	var f text.Face = face
	base := []widget.TextOpt{
		widget.TextOpts.Text("", &f, clr),
	}
	return widget.NewText(append(base, opts...)...)
}

// SetTextColor changes a Text row's color. Text.SetColor updates both its
// defined and computed params directly, so — unlike SetLabelColor — no
// re-validate is needed for it to take effect.
func SetTextColor(t *widget.Text, clr color.Color) {
	t.SetColor(clr)
}

// SetTextVisible shows or hides a Text row without removing it from its
// parent container, so a fixed-size pool of rows can be reused as the
// number of visible rows changes frame to frame.
func SetTextVisible(t *widget.Text, visible bool) {
	v := widget.Visibility_Show
	if !visible {
		v = widget.Visibility_Hide
	}
	t.GetWidget().SetVisibility(v)
}
