package ebit

import "image"

const (
	TileSize     = 16
	ScreenWidth  = 1280
	ScreenHeight = 720
	DungeonW     = 800
	PanelH       = 360
)

var (
	DungeonRect = image.Rect(0, 0, DungeonW, ScreenHeight)
	PanelRect   = image.Rect(DungeonW, 0, ScreenWidth, PanelH)
	LogRect     = image.Rect(DungeonW, PanelH, ScreenWidth, ScreenHeight)
)
