package world

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

// TestPath_StraightLine verifies that a path is found between two positions with no obstacles.
func TestPath_StraightLine(t *testing.T) {
	w := newWorld()
	from := types.Pos{X: 1, Y: 1}
	to := types.Pos{X: 4, Y: 1}

	path, err := w.Path(from, to, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(path) == 0 {
		t.Fatal("expected a path, got empty")
	}
	if path[len(path)-1] != to {
		t.Errorf("expected path to end at %v, got %v", to, path[len(path)-1])
	}
	if path[0] == from {
		t.Errorf("path should not include start position")
	}
}

// TestPath_AroundWall verifies that a path navigates around a blocking wall.
func TestPath_AroundWall(t *testing.T) {
	w := newWorld()
	// Block the direct route with a vertical wall at x=3, y=1..3
	w.SetWall(types.Pos{X: 3, Y: 1})
	w.SetWall(types.Pos{X: 3, Y: 2})
	w.SetWall(types.Pos{X: 3, Y: 3})

	from := types.Pos{X: 1, Y: 2}
	to := types.Pos{X: 5, Y: 2}

	path, err := w.Path(from, to, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(path) == 0 {
		t.Fatal("expected a path around the wall, got empty")
	}
	if path[len(path)-1] != to {
		t.Errorf("expected path to end at %v, got %v", to, path[len(path)-1])
	}
	for _, p := range path {
		if _, blocked := w.Blocked[p]; blocked {
			t.Errorf("path passes through blocked tile %v", p)
		}
	}
}

// TestPath_Unreachable verifies that an enclosed destination returns an error.
func TestPath_Unreachable(t *testing.T) {
	w := newWorld()
	// Surround (5,5) completely
	for _, p := range (types.Pos{X: 5, Y: 5}).Adjacent8() {
		w.SetWall(p)
	}

	from := types.Pos{X: 1, Y: 1}
	to := types.Pos{X: 5, Y: 5}

	path, err := w.Path(from, to, true)
	if err == nil {
		t.Error("expected error for unreachable destination, got nil")
	}
	if len(path) != 0 {
		t.Errorf("expected empty path for unreachable destination, got %v", path)
	}
}

// TestPath_SamePosition verifies that pathing from a tile to itself returns empty.
func TestPath_SamePosition(t *testing.T) {
	w := newWorld()
	pos := types.Pos{X: 3, Y: 3}

	path, err := w.Path(pos, pos, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(path) != 0 {
		t.Errorf("expected empty path for same position, got %v", path)
	}
}

// TestPath_Adjacent verifies that a single-step path to an adjacent tile returns one element.
func TestPath_Adjacent(t *testing.T) {
	w := newWorld()
	from := types.Pos{X: 3, Y: 3}
	to := types.Pos{X: 4, Y: 3}

	path, err := w.Path(from, to, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(path) != 1 {
		t.Fatalf("expected path of length 1, got %d", len(path))
	}
	if path[0] != to {
		t.Errorf("expected path[0] == %v, got %v", to, path[0])
	}
}

// TestPath_OccupantBlocks verifies that occupied tiles are not traversed.
// Creates a corridor (y=4) sealed by walls on y=3 and y=5, then places an
// actor in the middle — the only path is through the occupant, so no path exists.
func TestPath_OccupantBlocks(t *testing.T) {
	w := newWorld()
	for x := 0; x < 10; x++ {
		w.SetWall(types.Pos{X: x, Y: 3})
		w.SetWall(types.Pos{X: x, Y: 5})
	}
	_ = w.PlaceActor(types.ActorID(1), types.Pos{X: 5, Y: 4})

	from := types.Pos{X: 1, Y: 4}
	to := types.Pos{X: 8, Y: 4}

	_, err := w.Path(from, to, true)
	if err == nil {
		t.Error("expected error when path blocked by occupant, got nil")
	}
}
