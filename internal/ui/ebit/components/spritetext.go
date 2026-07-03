package components

import (
	"image"
	"image/color"
	"math"

	"github.com/dbd/ShellQuest/internal/ui/ebit/sprite"
	"github.com/ebitenui/ebitenui/widget"
	eb "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type SpriteTextWidget struct {
	w     *widget.Widget
	rect  image.Rectangle
	Sheet *eb.Image
	Icon  sprite.Sprite
	Text  string
	Face  *text.GoTextFace
	Color color.Color
	Scale float64
}

func NewSpriteTextWidget(sheet *eb.Image, icon sprite.Sprite, face *text.GoTextFace, scale float64) *SpriteTextWidget {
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
		DrawSprite(screen, w.Sheet, w.Icon, x, y, iconScale)
		DrawText(screen, w.Text, x+iconPx+4, y, w.Face, w.Color)
	}
}
func (w *SpriteTextWidget) Update(upd *widget.UpdateObject) { w.w.Update(upd) }
