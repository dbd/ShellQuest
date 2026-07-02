package ebit

import (
	"image"
	"image/color"
	"math"

	euimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	eb "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

func newPanelNineSlice(img *eb.Image) *euimage.NineSlice {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	return euimage.NewNineSlice(img, [3]int{16, w - 32, 16}, [3]int{16, h - 32, 16})
}

func newPanel(ns *euimage.NineSlice, layout widget.Layouter, opts ...widget.ContainerOpt) *widget.Container {
	base := []widget.ContainerOpt{
		widget.ContainerOpts.BackgroundImage(ns),
		widget.ContainerOpts.Layout(layout),
	}
	return widget.NewContainer(append(base, opts...)...)
}

type SpriteTextWidget struct {
	w     *widget.Widget
	rect  image.Rectangle
	Sheet *eb.Image
	Icon  Sprite
	Text  string
	Face  *text.GoTextFace
	Color color.Color
	Scale float64
}

func NewSpriteTextWidget(sheet *eb.Image, icon Sprite, face *text.GoTextFace, scale float64) *SpriteTextWidget {
	iw := widget.NewWidget()
	w := &SpriteTextWidget{w: iw, Sheet: sheet, Icon: icon, Face: face, Scale: scale}
	return w
}

func (w *SpriteTextWidget) GetWidget() *widget.Widget {
	return w.w
}

func (w *SpriteTextWidget) PreferredSize() (int, int) {
	h := int(20 * w.Scale)
	return h * 5, h
}

func (w *SpriteTextWidget) SetLocation(r image.Rectangle) {
	w.rect = r
	w.w.Rect = r
}

func (w *SpriteTextWidget) Validate() {}
func (w *SpriteTextWidget) Render(screen *eb.Image) {
	w.w.Render(screen)
	if w.Text != "" {
		x := w.rect.Min.X
		y := w.rect.Min.Y
		spriteH := w.rect.Dy()
		iconScale := float64(spriteH) / float64(w.Icon.W)
		iconPx := int(math.Round(float64(w.Icon.W) * iconScale))
		drawSprite(screen, w.Sheet, w.Icon, x, y, iconScale)
		drawText(screen, w.Text, x+iconPx+4, y, w.Face, w.Color)
	}
}
func (w *SpriteTextWidget) Update(upd *widget.UpdateObject) { w.w.Update(upd) }
