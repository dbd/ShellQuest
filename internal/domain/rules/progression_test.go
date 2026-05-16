package rules

import "testing"

func TestLevelForXP(t *testing.T) {
	data := []struct {
		xp   int
		want int
	}{
		{0, 1},
		{299, 1},
		{300, 2},
		{899, 2},
		{900, 3},
		{2700, 4},
		{6500, 5},
		{354999, 19},
		{355000, 20},
		{999999, 20},
	}
	for _, d := range data {
		if got := LevelForXP(d.xp); got != d.want {
			t.Errorf("LevelForXP(%d): want %d, got %d", d.xp, d.want, got)
		}
	}
}

func TestXPForCR(t *testing.T) {
	data := []struct {
		cr   float64
		want int
	}{
		{0, 10},
		{0.125, 25},
		{0.25, 50},
		{0.5, 100},
		{1, 200},
		{5, 1800},
		{20, 25000},
		{30, 155000},
	}
	for _, d := range data {
		if got := XPForCR(d.cr); got != d.want {
			t.Errorf("XPForCR(%v): want %d, got %d", d.cr, d.want, got)
		}
	}
}
