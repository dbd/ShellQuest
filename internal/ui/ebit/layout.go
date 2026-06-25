package ebit

import (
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

func deviceScale() float64 {
	if m := eb.Monitor(); m != nil {
		return m.DeviceScaleFactor()
	}
	return 1.0
}
