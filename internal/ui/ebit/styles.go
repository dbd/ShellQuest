package ebit

import "image/color"

// Terminal 256-color equivalents, matching internal/ui/tui/styles.go
var (
	ColorWhite       = color.White
	ColorGreen       = color.RGBA{R: 0x00, G: 0x87, B: 0x00, A: 0xFF} // 28
	ColorBrightGreen = color.RGBA{R: 0x00, G: 0xFF, B: 0x00, A: 0xFF} // 46
	ColorRed         = color.RGBA{R: 0xFF, G: 0x00, B: 0x00, A: 0xFF} // 196
	ColorYellow      = color.RGBA{R: 0xFF, G: 0xFF, B: 0x00, A: 0xFF} // 226
	ColorCyan        = color.RGBA{R: 0x5F, G: 0xFF, B: 0xFF, A: 0xFF} // 87
	ColorLightGrey   = color.RGBA{R: 0x8A, G: 0x8A, B: 0x8A, A: 0xFF} // 245
)

func hpColor(hp, maxHP int) color.Color {
	if maxHP == 0 {
		return ColorWhite
	}
	pct := float64(hp) / float64(maxHP)
	switch {
	case pct > 0.5:
		return ColorBrightGreen
	case pct > 0.25:
		return ColorYellow
	default:
		return ColorRed
	}
}
