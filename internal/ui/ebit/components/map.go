package components

import (
	"image"

	"github.com/ebitenui/ebitenui/widget"
	eb "github.com/hajimehoshi/ebiten/v2"
)

type MapWidget struct {
	w    *widget.Widget
	rect image.Rectangle
	size func() (int, int)
	draw func(screen *eb.Image, at image.Point)
}

func NewMapWidget(size func() (int, int), draw func(screen *eb.Image, at image.Point)) *MapWidget {
	w := &MapWidget{w: widget.NewWidget(), size: size, draw: draw}
	return w
}

func (w *MapWidget) GetWidget() *widget.Widget {
	return w.w
}

func (w *MapWidget) PreferredSize() (int, int) {
	return w.size()
}

func (w *MapWidget) SetLocation(r image.Rectangle) {
	w.rect = r
	w.w.Rect = r
}

func (w *MapWidget) Validate() {}

func (w *MapWidget) Render(screen *eb.Image) {
	w.w.Render(screen)
	w.draw(screen, w.rect.Min)
}

func (w *MapWidget) Update(upd *widget.UpdateObject) { w.w.Update(upd) }
