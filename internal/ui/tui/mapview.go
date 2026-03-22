package tui

import (
	"strings"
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
