package ebit

import (
	"image/color"

	euimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
)

// Terminal 256-color equivalents, matching internal/ui/tui/styles.go
var (
	colorWhite       = color.White
	colorBrightGreen = color.RGBA{R: 0x00, G: 0xFF, B: 0x00, A: 0xFF} // 46
	colorRed         = color.RGBA{R: 0xFF, G: 0x00, B: 0x00, A: 0xFF} // 196
	colorYellow      = color.RGBA{R: 0xFF, G: 0xFF, B: 0x00, A: 0xFF} // 226
	colorCyan        = color.RGBA{R: 0x5F, G: 0xFF, B: 0xFF, A: 0xFF} // 87
	colorLightGrey   = color.RGBA{R: 0x8A, G: 0x8A, B: 0x8A, A: 0xFF} // 245
	colorBackground  = color.RGBA{R: 0x26, G: 0x17, B: 0x14, A: 0xFF} // #1A1D29
	// colorGreen       = color.RGBA{R: 0x00, G: 0x87, B: 0x00, A: 0xFF} // 28
)

// listEntryColor is required by widget.List: unlike its other params, it has
// no built-in default and isn't sourced from a theme (this codebase doesn't
// configure one), so every widget.NewList call must pass it explicitly.
var listEntryColor = &widget.ListEntryColor{
	Unselected:                 colorWhite,
	Selected:                   colorBackground,
	DisabledUnselected:         colorLightGrey,
	DisabledSelected:           colorLightGrey,
	SelectingBackground:        colorLightGrey,
	SelectedBackground:         colorCyan,
	FocusedBackground:          colorLightGrey,
	SelectingFocusedBackground: colorLightGrey,
	SelectedFocusedBackground:  colorCyan,
	DisabledSelectedBackground: colorLightGrey,
}

// listScrollContainerImage is required by widget.List for the same reason as
// listEntryColor: ScrollContainer.Validate panics if Idle or Mask is nil.
var listScrollContainerImage = &widget.ScrollContainerImage{
	Idle: euimage.NewNineSliceColor(colorBackground),
	Mask: euimage.NewNineSliceColor(color.White),
}

// listSliderParams is required by widget.List for the same reason: the
// scrollbar handle is a plain widget.Button, and Button.draw dereferences
// its Image unconditionally (no nil-check, unlike the slider track).
var listSliderParams = &widget.SliderParams{
	TrackImage: &widget.SliderTrackImage{
		Idle: euimage.NewNineSliceColor(colorBackground),
	},
	HandleImage: &widget.ButtonImage{
		Idle:    euimage.NewNineSliceColor(colorLightGrey),
		Hover:   euimage.NewNineSliceColor(colorCyan),
		Pressed: euimage.NewNineSliceColor(colorCyan),
	},
}

func hpColor(hp, maxHP int) color.Color {
	if maxHP == 0 {
		return colorWhite
	}
	pct := float64(hp) / float64(maxHP)
	switch {
	case pct > 0.5:
		return colorBrightGreen
	case pct > 0.25:
		return colorYellow
	default:
		return colorRed
	}
}
