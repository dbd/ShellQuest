package tui

import (
	"strings"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

func renderMap(ctx RenderCtx, width, height, camX, camY int) string {
	var b strings.Builder
	m := ctx.frame.Map

	viewW := width
	viewH := height - 1

	for dy := 0; dy < viewH; dy++ {
		worldY := camY + dy
		if m.World == nil || worldY >= m.World.Height {
			break
		}
		for dx := 0; dx < viewW; dx++ {
			worldX := camX + dx
			if worldX >= m.World.Width {
				break
			}
			pos := types.Pos{X: worldX, Y: worldY}
			isCursor := ctx.TilePickPending && worldX == ctx.CursorPos.X && worldY == ctx.CursorPos.Y
			_, isAOE := ctx.HighlightedTiles[pos]
			actorID, hasActor := m.World.Occupant[pos]

			if isCursor {
				b.WriteString(CursorStyle.Render("X"))
			} else if isAOE {
				s := baseTileForPos(ctx, pos)
				if hasActor {
					s = actorTileForPos(ctx, actorID)
				}
				b.WriteString(AOEHighlightStyle.Render(s))
			} else if hasActor {
				b.WriteString(styledActor(ctx, actorID))
			} else {
				b.WriteString(styledTile(ctx, pos))
			}
		}
		b.WriteByte('\n')
	}
	return MapBorderStyle.Width(width).Height(height).Render(b.String())
}

func styledTile(ctx RenderCtx, pos types.Pos) string {
	s := baseTileForPos(ctx, pos)
	if ctx.frame.Map.World.Tiles[pos].Type == types.TileWall {
		return s
	}
	return FloorStyle.Render(s)
}

func styledActor(ctx RenderCtx, actorID types.ActorID) string {
	af, ok := ctx.frame.ActorMap[actorID]
	s := actorTileForPos(ctx, actorID)
	if !ok || af.IsPlayerControlled {
		return PlayerStyle.Render(s)
	}
	return ActorStyle.Render(s)
}
