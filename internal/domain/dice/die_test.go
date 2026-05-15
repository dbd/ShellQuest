package dice

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/rand"
)

func TestRoll(t *testing.T) {
	data := []struct {
		die    Die
		roll   int
		output int
	}{
		{D4, 2, 2},
		{D6, 4, 4},
		{D8, 6, 6},
		{D10, 8, 8},
		{D12, 10, 10},
		{D20, 12, 12},
		{D100, 14, 14},
	}
	for _, d := range data {
		rng := rand.NewFixed(d.roll)
		out := d.die.Roll(rng)
		if out != d.output {
			t.Errorf("expected %d, got %d", d.output, out)
		}
	}
}

func TestRollN(t *testing.T) {
	data := []struct {
		die    Die
		rolls  []int
		output int
	}{
		{D4, []int{2, 4, 2, 1}, 9},
		{D6, []int{5, 2, 6, 4}, 17},
		{D8, []int{8, 1}, 9},
	}
	for _, d := range data {
		rng := rand.NewFixed(d.rolls...)
		out := d.die.RollN(rng, len(d.rolls))
		if out != d.output {
			t.Errorf("expected %d, got %d", d.output, out)
		}
	}
}

func TestDiceRoll(t *testing.T) {
	data := []struct {
		dice   Dice
		rolls  []int
		output int
	}{
		{Dice{D4, D6}, []int{3, 5}, 8},
		{Dice{D8, D8, D8}, []int{7, 2, 5}, 14},
		{Dice{D10, D12}, []int{9, 11}, 20},
	}
	for _, d := range data {
		rng := rand.NewFixed(d.rolls...)
		out := d.dice.Roll(rng)
		if out != d.output {
			t.Errorf("expected %d, got %d", d.output, out)
		}
	}
}

func TestRepeatDie(t *testing.T) {
	data := []struct {
		die    Die
		count  int
		output Dice
	}{
		{D4, 4, Dice{D4, D4, D4, D4}},
		{D6, 12, Dice{D6, D6, D6, D6, D6, D6, D6, D6, D6, D6, D6, D6}},
		{D8, 2, Dice{D8, D8}},
	}
	for _, d := range data {
		out := RepeatDie(d.die, d.count)
		if len(out) != d.count {
			t.Errorf("expected %d, got %d", d.output, out)
		}
	}
}
