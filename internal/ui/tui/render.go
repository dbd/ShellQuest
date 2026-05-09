package tui

import (
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"
	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type RenderCtx struct {
	frame            client.Frame
	logsView         *viewport.Model
	reactionsList    *list.Model
	targetList       *list.Model
	spellList        *list.Model
	featureList      *list.Model
	inventoryList    *list.Model
	TilePickPending  bool
	CursorPos        types.Pos
	TargetPicksLeft  int
	HighlightedTiles map[types.Pos]struct{}
}
