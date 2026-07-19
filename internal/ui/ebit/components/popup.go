package components

import (
	"image"
	"image/color"

	euimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

func NewPopup(contents widget.Containerer, screenW, screenH int) *widget.Window {
	iw := widget.NewWindow(widget.WindowOpts.Contents(contents), widget.WindowOpts.Modal(), widget.WindowOpts.CloseMode(widget.NONE))
	w, h := contents.PreferredSize()
	r := image.Rect(0, 0, w, h).Add(image.Pt((screenW-w)/2, (screenH-h)/2))
	iw.SetLocation(r)
	return iw
}

// NewHeaderedPopup builds a bordered popup containing a header line above
// arbitrary content (a *widget.List today, any other
// PreferredSizeLocateableWidget later), centered in a screenW x screenH
// viewport.
func NewHeaderedPopup(ns *euimage.NineSlice, face *text.GoTextFace, clr color.Color, header string, content widget.PreferredSizeLocateableWidget, screenW, screenH int) *widget.Window {
	headerText := NewText(face, clr)
	headerText.Label = header

	body := NewVerticalContainer()
	body.AddChild(headerText, content)

	panel := NewPanel(ns, widget.NewAnchorLayout())
	panel.AddChild(body)

	return NewPopup(panel, screenW, screenH)
}
