package ebit

import (
	"image"
	"math"

	eb "github.com/hajimehoshi/ebiten/v2"
)

const (
	tileSize     = 16
	ScreenWidth  = 1280
	ScreenHeight = 720
	sidebarW     = 240
	mapW         = 800
	logW         = ScreenWidth - sidebarW - mapW
)

var (
	sidebarRect = image.Rect(0, 0, sidebarW, ScreenHeight)
	mapRect     = image.Rect(sidebarW, 0, sidebarW+mapW, ScreenHeight)
	logRect     = image.Rect(sidebarW+mapW, 0, ScreenWidth, ScreenHeight)
)

func deviceScale() float64 {
	if m := eb.Monitor(); m != nil {
		return m.DeviceScaleFactor()
	}
	return 1.0
}

func scaledRect(r image.Rectangle, s float64) image.Rectangle {
	return image.Rect(
		int(math.Round(float64(r.Min.X)*s)),
		int(math.Round(float64(r.Min.Y)*s)),
		int(math.Round(float64(r.Max.X)*s)),
		int(math.Round(float64(r.Max.Y)*s)),
	)
}
