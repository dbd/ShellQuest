package tui

import (
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"
	"github.com/dbd/ShellQuest/internal/client"
)

type RenderCtx struct {
	frame         client.Frame
	logsView      *viewport.Model
	reactionsList *list.Model
	targetList    *list.Model
	spellList     *list.Model
}
