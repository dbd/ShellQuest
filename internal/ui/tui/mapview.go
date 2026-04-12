package tui

import (
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/dbd/ShellQuest/internal/domain/types"
	domain_world "github.com/dbd/ShellQuest/internal/domain/world"
)

func renderMap(ctx RenderCtx, width, height int) string {
	var b strings.Builder
	rows := ctx.frame.Map.Glyphs
	if height > 1 && len(rows) > height {
		rows = rows[:height]
	}
	for _, y := range rows {
		for i, x := range y {
			b.WriteRune(x)
			if i < len(y)-1 {
				b.WriteByte(' ')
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

func GetWallBorderCharacter(w *domain_world.World, x, y int) string {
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
		neighbor := GetWallBorderCharacter(w, x+1, y)
		if slices.ContainsFunc([]string{
			b.Top,
			b.Bottom,
		}, func(e string) bool {
			return e == neighbor
		}) {
			return b.MiddleLeft
		}
		return b.Left
	case 2 | 4 | 8:
		neighbor := GetWallBorderCharacter(w, x, y+1)
		if slices.ContainsFunc([]string{
			b.BottomRight,
			b.BottomLeft,
			b.Bottom,
			b.Right,
			b.Left,
		}, func(e string) bool {
			return e == neighbor
		}) {
			return b.MiddleTop
		}
		return b.Top
	case 4 | 8 | 1:
		neighbor := GetWallBorderCharacter(w, x-1, y)
		if slices.ContainsFunc([]string{
			b.Top,
			b.Bottom,
		}, func(e string) bool {
			return e == neighbor
		}) {
			return b.MiddleRight
		}
		return b.Right
	case 8 | 1 | 2:
		neighbor := GetWallBorderCharacter(w, x, y-1)
		if slices.ContainsFunc([]string{
			b.TopRight,
			b.TopLeft,
			b.Top,
			b.Right,
			b.Left,
		}, func(e string) bool {
			return e == neighbor
		}) {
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
