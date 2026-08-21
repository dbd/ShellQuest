package components

import (
	"image"
	"image/color"

	euimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// NewPopup builds a window sized to exactly w x h, centered in a
// screenW x screenH viewport. The size is set once, directly — it is not
// derived from contents.PreferredSize(), which reflects contents' layout
// state at this exact construction call and can be stale (e.g. a
// *widget.List's rows aren't fully built until it's later validated as
// part of the running UI tree), and Window.SetLocation never recomputes
// the rect afterward, so an initial stale size would stick forever.
func NewPopup(contents widget.Containerer, w, h, screenW, screenH int) *widget.Window {
	iw := widget.NewWindow(widget.WindowOpts.Contents(contents), widget.WindowOpts.Modal(), widget.WindowOpts.CloseMode(widget.NONE))
	r := image.Rect(0, 0, w, h).Add(image.Pt((screenW-w)/2, (screenH-h)/2))
	iw.SetLocation(r)
	return iw
}

// NewHeaderedPopup builds a bordered popup containing a header line above
// arbitrary content (a *widget.List today, any other
// PreferredSizeLocateableWidget later), sized to a quarter of the
// screenW x screenH viewport and centered within it. The content is forced
// to fill the remaining space below the header via MinWidth/MinHeight
// (the same fields ListOpts.MinSize would set) rather than RowLayoutData's
// Stretch, which only affects the cross axis — for a vertical layout
// that's width, not the height that actually needs filling here. The
// header's *widget.Text is returned so callers whose header changes after
// construction (e.g. a "N remaining" count) can update its Label directly.
func NewHeaderedPopup(ns *euimage.NineSlice, face *text.GoTextFace, clr color.Color, header string, content widget.PreferredSizeLocateableWidget, screenW, screenH int) (*widget.Window, *widget.Text) {
	headerText := NewText(face, clr)
	headerText.Label = header

	w, h := screenW/4, screenH/4
	_, headerH := headerText.PreferredSize()
	content.GetWidget().MinWidth = w
	content.GetWidget().MinHeight = h - headerH

	body := NewVerticalContainer()
	body.AddChild(headerText, content)
	body.GetWidget().LayoutData = widget.AnchorLayoutData{StretchHorizontal: true, StretchVertical: true}

	panel := NewPanel(ns, widget.NewAnchorLayout())
	panel.AddChild(body)
	panel.GetWidget().MinWidth = w
	panel.GetWidget().MinHeight = h

	return NewPopup(panel, w, h, screenW, screenH), headerText
}
