package ebit

import (
	"image"
	"math"

	eb "github.com/hajimehoshi/ebiten/v2"
)

const (
	TileSize     = 16
	ScreenWidth  = 1280
	ScreenHeight = 720
	SidebarW     = 240
	DungeonW     = 800
	LogW         = ScreenWidth - SidebarW - DungeonW
)

var (
	SidebarRect = image.Rect(0, 0, SidebarW, ScreenHeight)
	DungeonRect = image.Rect(SidebarW, 0, SidebarW+DungeonW, ScreenHeight)
	LogRect     = image.Rect(SidebarW+DungeonW, 0, ScreenWidth, ScreenHeight)
)

func deviceScale() float64 {
	if m := eb.Monitor(); m != nil {
		return m.DeviceScaleFactor()
	}
	return 1.0
}

func ScaledRect(r image.Rectangle, s float64) image.Rectangle {
	return image.Rect(
		int(math.Round(float64(r.Min.X)*s)),
		int(math.Round(float64(r.Min.Y)*s)),
		int(math.Round(float64(r.Max.X)*s)),
		int(math.Round(float64(r.Max.Y)*s)),
	)
}
