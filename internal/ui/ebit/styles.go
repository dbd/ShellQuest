package ebit

import "image/color"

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
