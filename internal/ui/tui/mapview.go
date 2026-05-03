package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/dbd/ShellQuest/internal/domain/types"
	domain_world "github.com/dbd/ShellQuest/internal/domain/world"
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

// borderCache maps (x,y) to a computed border character.
// A nil pointer value means the tile is currently being computed (cycle detection).
type borderCache map[[2]int]*string

// GetWallBorderCharacter returns the box-drawing character for an opaque tile at (x,y).
// It uses memoization to detect and break cycles that would otherwise cause infinite recursion.
func GetWallBorderCharacter(w *domain_world.World, x, y int) string {
	cache := make(borderCache)
	return wallBorderChar(w, x, y, cache)
}

// wallBorderChar is the memoized implementation of GetWallBorderCharacter.
func wallBorderChar(w *domain_world.World, x, y int, cache borderCache) string {
	key := [2]int{x, y}
	if v, ok := cache[key]; ok {
		if v == nil {
			// Cycle detected — return a fallback that breaks the cycle gracefully.
			return wallBorderCycleFallback(w, x, y)
		}
		return *v
	}
	// Mark as computing before recursing.
	cache[key] = nil
	result := computeWallBorderChar(w, x, y, cache)
	cache[key] = &result
	return result
}

// wallBorderCycleFallback returns a safe character for a tile that is currently being computed
// (i.e., we detected a cycle). For 3-way tiles, returns the T-junction character, which causes
// the tile that called us to return the straight-line character, giving consistent results.
func wallBorderCycleFallback(w *domain_world.World, x, y int) string {
	b := lipgloss.DoubleBorder()
	n := w.IsOpaque(types.Pos{X: x, Y: y - 1})
	e := w.IsOpaque(types.Pos{X: x + 1, Y: y})
	s := w.IsOpaque(types.Pos{X: x, Y: y + 1})
	wst := w.IsOpaque(types.Pos{X: x - 1, Y: y})
	mask := 0
	if n {
		mask |= 1
	}
	if e {
		mask |= 2
	}
	if s {
		mask |= 4
	}
	if wst {
		mask |= 8
	}
	switch mask {
	case 1 | 2 | 4:
		return b.Left // ║ — causes the caller to return ║ (not T-junction)
	case 4 | 8 | 1:
		return b.Right // ║
	case 2 | 4 | 8:
		return b.MiddleTop // ╦ — causes case 8|1|2 caller to return ═
	case 8 | 1 | 2:
		return b.MiddleBottom // ╩ — causes case 2|4|8 caller to return ═
	}
	return " "
}

func computeWallBorderChar(w *domain_world.World, x, y int, cache borderCache) string {
	north := w.IsOpaque(types.Pos{X: x, Y: y - 1})
	east := w.IsOpaque(types.Pos{X: x + 1, Y: y})
	south := w.IsOpaque(types.Pos{X: x, Y: y + 1})
	west := w.IsOpaque(types.Pos{X: x - 1, Y: y})
	northEast := w.IsOpaque(types.Pos{X: x + 1, Y: y - 1})
	northWest := w.IsOpaque(types.Pos{X: x - 1, Y: y - 1})
	southEast := w.IsOpaque(types.Pos{X: x + 1, Y: y + 1})
	southWest := w.IsOpaque(types.Pos{X: x - 1, Y: y + 1})

	// Bitmask: N=1, E=2, S=4, W=8
	mask := 0
	if north {
		mask |= 1
	}
	if east {
		mask |= 2
	}
	if south {
		mask |= 4
	}
	if west {
		mask |= 8
	}
	diagMask := 0
	if !northEast {
		diagMask |= 1
	}
	if !northWest {
		diagMask |= 2
	}
	if !southEast {
		diagMask |= 4
	}
	if !southWest {
		diagMask |= 8
	}

	b := lipgloss.DoubleBorder()

	switch mask {

	case 1:
		return b.Right
	case 2:
		return b.Bottom
	case 4:
		return b.Left
	case 8:
		return b.Top
	case 1 | 4: // N + S
		return b.Left // vertical line
	case 2 | 8: // E + W
		return b.Top // horizontal line
	case 1 | 2: // N + E
		return b.BottomLeft
	case 2 | 4: // E + S
		return b.TopLeft
	case 4 | 8: // S + W
		return b.TopRight
	case 8 | 1: // W + N
		return b.BottomRight
	case 1 | 2 | 4:
		neighbor := wallBorderChar(w, x+1, y, cache)
		if neighbor == b.Top ||
			neighbor == b.Bottom ||
			neighbor == b.TopRight ||
			neighbor == b.BottomRight {
			return b.MiddleLeft
		}
		return b.Left
	case 2 | 4 | 8:
		neighbor := wallBorderChar(w, x, y+1, cache)
		if neighbor == b.BottomRight ||
			neighbor == b.BottomLeft ||
			neighbor == b.Bottom ||
			neighbor == b.Right ||
			neighbor == b.Left {
			return b.MiddleTop
		}
		return b.Top
	case 4 | 8 | 1:
		neighbor := wallBorderChar(w, x-1, y, cache)
		if neighbor == b.Top ||
			neighbor == b.Bottom ||
			neighbor == b.TopLeft ||
			neighbor == b.BottomLeft {
			return b.MiddleRight
		}
		return b.Right
	case 8 | 1 | 2:
		neighbor := wallBorderChar(w, x, y-1, cache)
		if neighbor == b.TopRight ||
			neighbor == b.TopLeft ||
			neighbor == b.Top ||
			neighbor == b.Right ||
			neighbor == b.Left {
			return b.MiddleBottom
		}
		return b.Bottom
	case 1 | 2 | 4 | 8:
		switch diagMask {
		case 1:
			return b.BottomLeft
		case 2:
			return b.BottomRight
		case 4:
			return b.TopLeft
		case 8:
			return b.TopRight
		case 1 | 2: // NE / NW
			return b.MiddleBottom
		case 1 | 4: // NE / SE
			return b.MiddleLeft
		case 1 | 8: // NE / SW
			return b.Middle
		case 2 | 4: // NW / SE
			return b.Middle
		case 2 | 8: // NW / SW
			return b.MiddleRight
		case 4 | 8: // SE / SW
			return b.MiddleTop
		case 2 | 4 | 8:
			return b.Middle
		case 1 | 4 | 8:
			return b.Middle
		case 1 | 2 | 8:
			return b.Middle
		case 1 | 2 | 4:
			return b.Middle
		case 1 | 2 | 4 | 8:
			return b.Middle
		}

	}

	return " "
}
