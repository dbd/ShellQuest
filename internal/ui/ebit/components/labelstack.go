package components

import (
	"image/color"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// NewLabelStack returns a vertical container holding count pre-allocated,
// initially hidden text rows. Callers reuse the returned rows each frame
// (set text, color, and visibility) instead of rebuilding the tree — the
// standard way to do a variable-length line list in ebitenui's retained-mode
// model. It's a plain list: panel chrome (border, padding) is the caller's
// job. Rows are widget.Text rather than widget.Label — see NewText.
func NewLabelStack(face *text.GoTextFace, count int) (*widget.Container, []*widget.Text) {
	root := NewVerticalContainer(widget.ContainerOpts.WidgetOpts(Stretch))

	rows := make([]*widget.Text, count)
	children := make([]widget.PreferredSizeLocateableWidget, count)
	for i := range rows {
		t := NewText(face, color.White, widget.TextOpts.WidgetOpts(Stretch))
		SetTextVisible(t, false)
		rows[i] = t
		children[i] = t
	}
	root.AddChild(children...)

	return root, rows
}
