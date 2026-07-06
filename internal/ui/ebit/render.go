package ebit

import (
	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/domain/types"
	euimage "github.com/ebitenui/ebitenui/image"
	eb "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type RenderCtx struct {
	hasFrame         bool
	frame            client.Frame
	face             *text.GoTextFace
	sheet            *eb.Image
	dungeonSheet     *eb.Image
	borders          *eb.Image
	ui               *eb.Image
	stats            *eb.Image
	panelNS          *euimage.NineSlice
	sidebarPanel     sidebarPanel
	logPanel         logPanel
	scale            float64
	mapImg           *eb.Image
	TilePickPending  bool
	CursorPos        types.Pos
	HighlightedTiles map[types.Pos]bool
}
