package components

import (
	"image/color"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// NewLabelStack returns a vertical container holding count pre-allocated,
// initially hidden labels. Callers reuse the returned labels each frame (set
// text, color, and visibility) instead of rebuilding the tree — the standard
// way to do a variable-length line list in ebitenui's retained-mode model.
// It's a plain list: panel chrome (border, padding) is the caller's job.
func NewLabelStack(face *text.GoTextFace, count int) (*widget.Container, []*widget.Label) {
	root := NewVerticalContainer(widget.ContainerOpts.WidgetOpts(Stretch))

	labels := make([]*widget.Label, count)
	children := make([]widget.PreferredSizeLocateableWidget, count)
	for i := range labels {
		l := NewLabel("", face, color.White, widget.LabelOpts.TextOpts(widget.TextOpts.WidgetOpts(Stretch)))
		SetLabelVisible(l, false)
		labels[i] = l
		children[i] = l
	}
	root.AddChild(children...)

	return root, labels
}
