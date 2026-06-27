package ebit

import (
	eb "github.com/hajimehoshi/ebiten/v2"
)

const (
	tileSize     = 16
	ScreenWidth  = 1280
	ScreenHeight = 720
	panelGap     = 4
	sidebarW     = 240
	logW         = 240
	mapW         = ScreenWidth - sidebarW - logW - 4*panelGap
)

const tileZoom = 3.0

func deviceScale() float64 {
	if m := eb.Monitor(); m != nil {
		return m.DeviceScaleFactor()
	}
	return 1.0
}
