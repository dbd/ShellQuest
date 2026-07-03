package sprite

var DefaultBorder = NineSliceSheet{
	TopLeft:     Sprite{X: 0, Y: 0, W: 16, H: 16},
	Top:         Sprite{X: 16, Y: 0, W: 16, H: 16},
	TopRight:    Sprite{X: 32, Y: 0, W: 16, H: 16},
	Left:        Sprite{X: 0, Y: 16, W: 16, H: 16},
	Center:      Sprite{X: 16, Y: 16, W: 16, H: 16},
	Right:       Sprite{X: 32, Y: 16, W: 16, H: 16},
	BottomLeft:  Sprite{X: 0, Y: 32, W: 16, H: 16},
	Bottom:      Sprite{X: 16, Y: 32, W: 16, H: 16},
	BottomRight: Sprite{X: 32, Y: 32, W: 16, H: 16},
}
