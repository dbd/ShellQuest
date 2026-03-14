package world

import (
	"strings"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

// Print renders the world as a grid string.
// Walls are '#', floors are '.', and actors are represented by
// letters A-Z in the order provided by actorLabels (keyed by ActorID).
// Actors not in actorLabels fall back to '@'.
func (w *World) Print(actorLabels map[types.ActorID]rune) string {
	var sb strings.Builder
	for y := range w.Height {
		for x := range w.Width {
			p := types.Pos{X: x, Y: y}
			if id, ok := w.Occupant[p]; ok {
				if label, ok := actorLabels[id]; ok {
					sb.WriteRune(label)
				} else {
					sb.WriteRune('@')
				}
			} else if _, ok := w.Blocked[p]; ok {
				sb.WriteRune('#')
			} else {
				sb.WriteRune('·')
			}
		}
		sb.WriteRune('\n')
	}
	return sb.String()
}
