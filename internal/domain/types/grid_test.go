package types

import "testing"

func TestGrid_InBounds(t *testing.T) {
	g := NewGrid[bool](10, 5)

	tests := []struct {
		pos  Pos
		want bool
	}{
		{Pos{X: 0, Y: 0}, true},
		{Pos{X: 9, Y: 4}, true},
		{Pos{X: 9, Y: 0}, true},
		{Pos{X: 0, Y: 4}, true},
		{Pos{X: -1, Y: 0}, false},
		{Pos{X: 0, Y: -1}, false},
		{Pos{X: 10, Y: 0}, false},
		{Pos{X: 0, Y: 5}, false},
		{Pos{X: 10, Y: 5}, false},
	}
	for _, tt := range tests {
		if got := g.InBounds(tt.pos); got != tt.want {
			t.Errorf("InBounds(%v): want %v, got %v", tt.pos, tt.want, got)
		}
	}
}
