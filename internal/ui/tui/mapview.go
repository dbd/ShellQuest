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
		if worldY >= len(m.Glyphs) {
			break
		}
		row := m.Glyphs[worldY]
		for dx := 0; dx < viewW; dx++ {
			worldX := camX + dx
			if worldX >= len(row) {
				break
			}
			pos := types.Pos{X: worldX, Y: worldY}
			isCursor := ctx.TilePickPending && worldX == ctx.CursorPos.X && worldY == ctx.CursorPos.Y
			_, isAOE := ctx.HighlightedTiles[pos]
			if isCursor {
				b.WriteString(CursorStyle.Render("X"))
			} else if isAOE {
				if m.World != nil && m.World.IsOpaque(pos) {
					b.WriteString(AOEHighlightStyle.Render(GetWallBorderCharacter(m.World, worldX, worldY)))
				} else {
					b.WriteString(AOEHighlightStyle.Render(string(row[worldX])))
				}
			} else if m.World != nil && m.World.IsOpaque(pos) {
				b.WriteString(GetWallBorderCharacter(m.World, worldX, worldY))
			} else {
				b.WriteString(getGlyphStyle(row[worldX]))
			}
		}
		b.WriteByte('\n')
	}
	return MapBorderStyle.Width(width).Height(height).Render(b.String())
}

func getGlyphStyle(glyph rune) string {
	switch glyph {
	case '@':
		return PlayerStyle.Render("@")
	case '·':
		return FloorStyle.Render("·")
	default:
		return ActorStyle.Render(string(glyph))
	}
}
