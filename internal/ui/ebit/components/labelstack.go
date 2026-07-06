package components

import (
	"image/color"

	euimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// NewLabelStack builds a bordered panel containing count pre-allocated,
// initially hidden labels stacked vertically. Callers reuse the returned
// labels each frame (set text, color, and visibility) instead of rebuilding
// the tree, which is how a variable-length, scrollable line list is done in
// ebitenui's retained-mode model.
func NewLabelStack(ns *euimage.NineSlice, face *text.GoTextFace, pad, count int) (*widget.Container, []*widget.Label) {
	root := NewPanel(ns, widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(widget.DirectionVertical),
		widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(pad)),
		widget.RowLayoutOpts.Spacing(0),
	))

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
