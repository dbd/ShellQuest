package world

import (
	"strings"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

func runeAt(line string, col int) rune {
	runes := []rune(line)
	if col >= len(runes) {
		return 0
	}
	return runes[col]
}

func TestPrint_EmptyWorld(t *testing.T) {
	w := New(3, 2)
	out := w.Print(nil)
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(lines))
	}
	for _, line := range lines {
		for _, ch := range line {
			if ch != '·' {
				t.Errorf("expected floor '·', got %q", ch)
			}
		}
	}
}

func TestPrint_ActorWithLabel(t *testing.T) {
	w := New(5, 5)
	id := types.ActorID(1)
	if err := w.PlaceActor(id, types.Pos{X: 2, Y: 1}); err != nil {
		t.Fatalf("PlaceActor: %v", err)
	}
	out := w.Print(map[types.ActorID]rune{id: 'A'})
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if ch := runeAt(lines[1], 2); ch != 'A' {
		t.Errorf("expected 'A' at (2,1), got %q", ch)
	}
}

func TestPrint_ActorWithoutLabel_FallsBackToAt(t *testing.T) {
	w := New(5, 5)
	id := types.ActorID(2)
	if err := w.PlaceActor(id, types.Pos{X: 0, Y: 0}); err != nil {
		t.Fatalf("PlaceActor: %v", err)
	}
	out := w.Print(map[types.ActorID]rune{}) // no label for this actor
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if ch := runeAt(lines[0], 0); ch != '@' {
		t.Errorf("expected '@' for unlabeled actor, got %q", ch)
	}
}

func TestPrint_BlockedCell(t *testing.T) {
	w := New(3, 3)
	p := types.Pos{X: 1, Y: 1}
	w.Tiles[p] = types.Tile{Pos: p, Blocked: true}
	out := w.Print(nil)
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if ch := runeAt(lines[1], 1); ch != '#' {
		t.Errorf("expected '#' for blocked cell, got %q", ch)
	}
}
