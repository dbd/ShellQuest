package grid

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TestPercentile(t *testing.T) {
	width, height := 5, 2
	values := []uint64{70, 20, 100, 50, 10, 90, 40, 60, 30, 80}
	g := types.NewGrid[uint64](width, height)
	for i, v := range values {
		g.Set(types.Pos{X: i % width, Y: i / width}, v)
	}

	tests := []struct {
		name  string
		mille int
		want  uint64
	}{
		{"0 is the lowest", 0, 10},
		{"between cells rounds down", 250, 30},
		{"500 has half the cells below it", 500, 60},
		{"1000 is the highest", 1000, 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Percentile(g, tt.mille); got != tt.want {
				t.Errorf("Percentile(%d) = %d, want %d", tt.mille, got, tt.want)
			}
		})
	}
}
