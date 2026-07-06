package components

import "github.com/ebitenui/ebitenui/widget"

// Stretch is layout data that makes a widget fill the cross-axis of its
// parent RowLayout container.
var Stretch = widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})

func NewVerticalContainer(opts ...widget.ContainerOpt) *widget.Container {
	return newRowContainer(widget.DirectionVertical, opts...)
}

func NewHorizontalContainer(opts ...widget.ContainerOpt) *widget.Container {
	return newRowContainer(widget.DirectionHorizontal, opts...)
}

func newRowContainer(dir widget.Direction, opts ...widget.ContainerOpt) *widget.Container {
	base := []widget.ContainerOpt{
		widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(dir))),
	}
	return widget.NewContainer(append(base, opts...)...)
}
