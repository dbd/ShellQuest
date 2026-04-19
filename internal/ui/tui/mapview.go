package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/dbd/ShellQuest/internal/domain/types"
	domain_world "github.com/dbd/ShellQuest/internal/domain/world"
)

func renderMap(ctx RenderCtx, width, height int) string {
	var b strings.Builder
	m := ctx.frame.Map
	rows := m.Glyphs
	if height > 1 && len(rows) > height {
		rows = rows[:height]
	}
	for yIdx, row := range rows {
		for x, glyph := range row {
			if m.World != nil && m.World.IsOpaque(types.Pos{X: x, Y: yIdx}) {
				b.WriteString(GetWallBorderCharacter(m.World, x, yIdx))
			} else {
				b.WriteRune(glyph)
			}
		}
		b.WriteByte('\n')
	}
	return MapBorderStyle.Width(width).Height(height).Render(b.String())
}

// RenderMap renders the game map with actors and enhanced wall borders.
// TODO: update to use *domain_world.World once client has a world copy.
// func RenderMap(ctx RenderCtx) string {
// 	snap := ctx.Snap
// 	width := ctx.Width
// 	height := ctx.Height
// 	var sb strings.Builder
//
// 	actorMap := make(map[string]*types.ActorRender)
// 	for i := range snap.Actors {
// 		key := fmt.Sprintf("%d,%d", snap.Actors[i].X, snap.Actors[i].Y)
// 		actorMap[key] = &snap.Actors[i]
// 	}
//
// 	contentHeight := height - 2
// 	contentWidth := width - 2
// 	for y := 0; y < snap.Height && y < contentHeight; y++ {
// 		for x := 0; x < snap.Width && x < contentWidth; x++ {
// 			key := fmt.Sprintf("%d,%d", x, y)
// 			if actor, ok := actorMap[key]; ok {
// 				var actorStyle lipgloss.Style
// 				if actor.IsPlayer {
// 					actorStyle = styles.PlayerStyle
// 				} else if actor.Glyph == 'g' {
// 					actorStyle = styles.NPCStyle
// 				} else {
// 					actorStyle = styles.ActorStyle
// 				}
// 				if actor.ID == ctx.SelectedTargetID {
// 					actorStyle = actorStyle.Bold(true)
// 				}
// 				if !actor.IsAlive {
// 					actorStyle = actorStyle.Foreground(styles.DarkGrey)
// 				}
// 				sb.WriteString(actorStyle.Render(fmt.Sprintf("%c", actor.Glyph)))
// 			} else {
// 				tile := snap.TileAt(x, y)
// 				switch tile {
// 				case '#':
// 					borderChar := GetWallBorderCharacter(w, x, y)
// 					sb.WriteString(styles.WallStyle.Render(borderChar))
// 				case ' ':
// 					sb.WriteRune(' ')
// 				default:
// 					sb.WriteString(styles.FloorStyle.Render("·"))
// 				}
// 			}
// 		}
// 		sb.WriteRune('\n')
// 	}
//
// 	mapStyle := styles.MapBorderStyle
// 	return mapStyle.MaxWidth(width).MaxHeight(height).Render(sb.String())
// }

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
