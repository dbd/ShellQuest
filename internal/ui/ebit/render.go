package ebit

import (
	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/domain/types"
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
	scale            float64
	logScroll        int
	sidebarImg       *eb.Image
	mapImg           *eb.Image
	logImg           *eb.Image
	TilePickPending  bool
	CursorPos        types.Pos
	HighlightedTiles map[types.Pos]bool
}
