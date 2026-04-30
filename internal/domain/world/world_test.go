package world

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

func newWorld() *World {
	return New(10, 10)
}

// --- New / Bounds ---

func TestNew_Bounds(t *testing.T) {
	w := New(8, 5)
	h, width := w.Bounds()
	if h != 5 || width != 8 {
		t.Errorf("expected (5,8), got (%d,%d)", h, width)
	}
}

// --- tile mutation ---

func TestSetWall_BlocksAndOpaques(t *testing.T) {
	w := newWorld()
	p := types.Pos{X: 1, Y: 1}
	w.SetWall(p)
	if w.IsPassable(p) {
		t.Error("expected blocked after SetWall")
	}
	if !w.IsOpaque(p) {
		t.Error("expected opaque after SetWall")
	}
}

func TestSetFloor_ClearsWall(t *testing.T) {
	w := newWorld()
	p := types.Pos{X: 1, Y: 1}
	w.SetWall(p)
	w.SetFloor(p)
	if !w.IsPassable(p) {
		t.Error("expected passable after SetFloor")
	}
	if w.IsOpaque(p) {
		t.Error("expected not opaque after SetFloor")
	}
}

func TestSetVoid(t *testing.T) {
	// SetVoid adds to Blocked then removes from Blocked — net result: not blocked
	w := newWorld()
	p := types.Pos{X: 2, Y: 2}
	w.SetVoid(p)
	if !w.IsPassable(p) {
		t.Error("expected passable after SetVoid (adds then removes block)")
	}
}

func TestClearTile(t *testing.T) {
	w := newWorld()
	p := types.Pos{X: 1, Y: 1}
	w.SetWall(p)
	w.ClearTile(p)
	if !w.IsPassable(p) {
		t.Error("expected passable after ClearTile")
	}
	if w.IsOpaque(p) {
		t.Error("expected transparent after ClearTile")
	}
}

// --- InBounds ---

func TestInBounds(t *testing.T) {
	w := newWorld()
	data := []struct {
		p   types.Pos
		out bool
	}{
		{types.Pos{X: 0, Y: 0}, true},
		{types.Pos{X: 9, Y: 9}, true},
		{types.Pos{X: 10, Y: 0}, false},
		{types.Pos{X: 0, Y: 10}, false},
		{types.Pos{X: -1, Y: 0}, false},
	}
	for _, d := range data {
		if got := w.InBounds(d.p); got != d.out {
			t.Errorf("InBounds(%v): expected %t, got %t", d.p, d.out, got)
		}
	}
}

// --- IsPassable ---

func TestIsPassable_OOB(t *testing.T) {
	w := newWorld()
	if w.IsPassable(types.Pos{X: -1, Y: 0}) {
		t.Error("expected not passable out of bounds")
	}
}

// --- IsOpaque ---

func TestIsOpaque_OOB(t *testing.T) {
	w := newWorld()
	if !w.IsOpaque(types.Pos{X: -1, Y: 0}) {
		t.Error("expected opaque out of bounds")
	}
}

func TestIsOpaque_InBoundsNotOpaque(t *testing.T) {
	w := newWorld()
	if w.IsOpaque(types.Pos{X: 0, Y: 0}) {
		t.Error("expected not opaque for empty tile")
	}
}

// --- PlaceActor ---

func TestPlaceActor_Success(t *testing.T) {
	w := newWorld()
	if err := w.PlaceActor(1, types.Pos{X: 1, Y: 1}); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	pos, ok := w.PosOf(1)
	if !ok || pos.X != 1 || pos.Y != 1 {
		t.Errorf("expected actor at {1,1}, got %v ok=%t", pos, ok)
	}
}

func TestPlaceActor_OutOfBounds(t *testing.T) {
	w := newWorld()
	if err := w.PlaceActor(1, types.Pos{X: 99, Y: 99}); err == nil {
		t.Error("expected error for out-of-bounds placement")
	}
}

func TestPlaceActor_Blocked(t *testing.T) {
	w := newWorld()
	p := types.Pos{X: 2, Y: 2}
	w.SetWall(p)
	if err := w.PlaceActor(1, p); err == nil {
		t.Error("expected error placing on wall")
	}
}

func TestPlaceActor_Occupied(t *testing.T) {
	w := newWorld()
	p := types.Pos{X: 3, Y: 3}
	_ = w.PlaceActor(1, p)
	if err := w.PlaceActor(2, p); err == nil {
		t.Error("expected error for occupied tile")
	}
}

func TestPlaceActor_MovesExisting(t *testing.T) {
	// Placing same actor again clears old position.
	w := newWorld()
	_ = w.PlaceActor(1, types.Pos{X: 1, Y: 1})
	if err := w.PlaceActor(1, types.Pos{X: 2, Y: 2}); err != nil {
		t.Fatalf("expected no error re-placing actor, got %v", err)
	}
	_, occupied := w.ActorAt(types.Pos{X: 1, Y: 1})
	if occupied {
		t.Error("expected old position vacated")
	}
}

// --- MoveActor ---

func TestMoveActor_Success(t *testing.T) {
	w := newWorld()
	_ = w.PlaceActor(1, types.Pos{X: 0, Y: 0})
	if err := w.MoveActor(1, types.Pos{X: 1, Y: 0}); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	pos, _ := w.PosOf(1)
	if pos.X != 1 {
		t.Errorf("expected X=1, got %d", pos.X)
	}
}

func TestMoveActor_NotInWorld(t *testing.T) {
	w := newWorld()
	if err := w.MoveActor(99, types.Pos{X: 1, Y: 1}); err == nil {
		t.Error("expected error for unknown actor")
	}
}

func TestMoveActor_OutOfBounds(t *testing.T) {
	w := newWorld()
	_ = w.PlaceActor(1, types.Pos{X: 0, Y: 0})
	if err := w.MoveActor(1, types.Pos{X: 99, Y: 99}); err == nil {
		t.Error("expected error for out-of-bounds destination")
	}
}

func TestMoveActor_Blocked(t *testing.T) {
	w := newWorld()
	_ = w.PlaceActor(1, types.Pos{X: 0, Y: 0})
	w.SetWall(types.Pos{X: 1, Y: 0})
	if err := w.MoveActor(1, types.Pos{X: 1, Y: 0}); err == nil {
		t.Error("expected error for blocked destination")
	}
}

func TestMoveActor_OccupiedByOther(t *testing.T) {
	w := newWorld()
	_ = w.PlaceActor(1, types.Pos{X: 0, Y: 0})
	_ = w.PlaceActor(2, types.Pos{X: 1, Y: 0})
	if err := w.MoveActor(1, types.Pos{X: 1, Y: 0}); err == nil {
		t.Error("expected error for occupied destination")
	}
}

// --- RemoveActor ---

func TestRemoveActor_Success(t *testing.T) {
	w := newWorld()
	p := types.Pos{X: 1, Y: 1}
	_ = w.PlaceActor(1, p)
	if err := w.RemoveActor(1); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if _, ok := w.PosOf(1); ok {
		t.Error("expected actor removed")
	}
	if _, ok := w.ActorAt(p); ok {
		t.Error("expected tile vacated")
	}
}

func TestRemoveActor_NotInWorld(t *testing.T) {
	w := newWorld()
	if err := w.RemoveActor(99); err == nil {
		t.Error("expected error for unknown actor")
	}
}

// --- Swap ---

func TestSwap_Success(t *testing.T) {
	w := newWorld()
	_ = w.PlaceActor(1, types.Pos{X: 0, Y: 0})
	_ = w.PlaceActor(2, types.Pos{X: 1, Y: 1})
	if err := w.Swap(1, 2); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	p1, _ := w.PosOf(1)
	p2, _ := w.PosOf(2)
	if p1.X != 1 || p1.Y != 1 {
		t.Errorf("expected actor 1 at {1,1}, got %v", p1)
	}
	if p2.X != 0 || p2.Y != 0 {
		t.Errorf("expected actor 2 at {0,0}, got %v", p2)
	}
}

func TestSwap_MissingA(t *testing.T) {
	w := newWorld()
	_ = w.PlaceActor(2, types.Pos{X: 1, Y: 1})
	if err := w.Swap(1, 2); err == nil {
		t.Error("expected error when actor a not in world")
	}
}

func TestSwap_MissingB(t *testing.T) {
	w := newWorld()
	_ = w.PlaceActor(1, types.Pos{X: 0, Y: 0})
	if err := w.Swap(1, 2); err == nil {
		t.Error("expected error when actor b not in world")
	}
}

// --- ActorAt / PosOf ---

func TestActorAt_NotFound(t *testing.T) {
	w := newWorld()
	_, ok := w.ActorAt(types.Pos{X: 5, Y: 5})
	if ok {
		t.Error("expected not found")
	}
}

func TestPosOf_NotFound(t *testing.T) {
	w := newWorld()
	_, ok := w.PosOf(42)
	if ok {
		t.Error("expected not found")
	}
}

// --- ActorsInArea ---

func TestActorsInWorld(t *testing.T) {
	w := newWorld()
	_ = w.PlaceActor(1, types.Pos{X: 0, Y: 0})
	_ = w.PlaceActor(2, types.Pos{X: 1, Y: 1})
	actors := w.ActorsInWorld()
	if len(actors) != 2 {
		t.Errorf("expected 2 actors, got %d", len(actors))
	}
}

// --- Distance ---

func TestDistance(t *testing.T) {
	w := newWorld()
	data := []struct {
		a, b types.Pos
		out  types.DistanceTiles
	}{
		{types.Pos{X: 0, Y: 0}, types.Pos{X: 3, Y: 0}, 3},
		{types.Pos{X: 0, Y: 0}, types.Pos{X: 0, Y: 4}, 4},
		{types.Pos{X: 0, Y: 0}, types.Pos{X: 3, Y: 4}, 4}, // Chebyshev: max(3,4)
		{types.Pos{X: 5, Y: 5}, types.Pos{X: 5, Y: 5}, 0},
	}
	for _, d := range data {
		if got := w.Distance(d.a, d.b); got != d.out {
			t.Errorf("Distance(%v,%v): expected %d, got %d", d.a, d.b, d.out, got)
		}
	}
}

// --- IsAdjacent ---

func TestIsAdjacent(t *testing.T) {
	w := newWorld()
	data := []struct {
		a, b types.Pos
		out  bool
	}{
		{types.Pos{X: 0, Y: 0}, types.Pos{X: 1, Y: 0}, true},
		{types.Pos{X: 0, Y: 0}, types.Pos{X: 2, Y: 0}, false},
		{types.Pos{X: 0, Y: 0}, types.Pos{X: 1, Y: 1}, true}, // diagonal
	}
	for _, d := range data {
		if got := w.IsAdjacent(d.a, d.b); got != d.out {
			t.Errorf("IsAdjacent(%v,%v): expected %t, got %t", d.a, d.b, d.out, got)
		}
	}
}

// --- InRange ---

func TestInRange(t *testing.T) {
	w := newWorld()
	center := types.Pos{X: 5, Y: 5}
	tiles := w.InRange(center, types.DistanceTiles(1))
	// radius 1 Chebyshev square: all tiles where max(|dx|,|dy|) <= 1, within bounds
	if len(tiles) == 0 {
		t.Error("expected non-empty result")
	}
	for _, p := range tiles {
		if w.Distance(center, p) > 1 {
			t.Errorf("tile %v is outside radius 1", p)
		}
	}
}

// --- HasLineOfSight ---

func TestHasLineOfSight_Clear(t *testing.T) {
	w := newWorld()
	if !w.HasLineOfSight(types.Pos{X: 0, Y: 0}, types.Pos{X: 5, Y: 5}) {
		t.Error("expected LOS on clear path")
	}
}

func TestHasLineOfSight_Blocked(t *testing.T) {
	w := newWorld()
	w.SetWall(types.Pos{X: 3, Y: 0})
	// straight horizontal path blocked by wall at x=3
	if w.HasLineOfSight(types.Pos{X: 0, Y: 0}, types.Pos{X: 5, Y: 0}) {
		t.Error("expected no LOS through wall")
	}
}

func TestHasLineOfSight_OOB(t *testing.T) {
	w := newWorld()
	if w.HasLineOfSight(types.Pos{X: -1, Y: 0}, types.Pos{X: 5, Y: 5}) {
		t.Error("expected false for out-of-bounds source")
	}
	if w.HasLineOfSight(types.Pos{X: 0, Y: 0}, types.Pos{X: 99, Y: 99}) {
		t.Error("expected false for out-of-bounds target")
	}
}

func TestHasLineOfSight_Adjacent(t *testing.T) {
	w := newWorld()
	if !w.HasLineOfSight(types.Pos{X: 0, Y: 0}, types.Pos{X: 1, Y: 0}) {
		t.Error("expected LOS to adjacent tile")
	}
}

func TestHasLineOfSight_NegativeDirection(t *testing.T) {
	w := newWorld()
	// from (5,5) to (0,0): dx<0 and dy<0 — exercises negative sx/sy branches
	if !w.HasLineOfSight(types.Pos{X: 5, Y: 5}, types.Pos{X: 0, Y: 0}) {
		t.Error("expected LOS on clear path in negative direction")
	}
}

// --- TilesInArea ---

func TestTilesInArea_None(t *testing.T) {
	w := newWorld()
	_, err := w.TilesInArea(types.Pos{}, types.Pos{}, types.AreaSpec{Shape: types.AreaNone})
	if err == nil {
		t.Error("expected error for AreaNone")
	}
}

func TestTilesInArea_Sphere(t *testing.T) {
	w := newWorld()
	center := types.Pos{X: 5, Y: 5}
	tiles, err := w.TilesInArea(center, center, types.AreaSpec{Shape: types.AreaSphere, Radius: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Chebyshev radius 1: 3×3 square = 9 tiles
	if len(tiles) != 9 {
		t.Errorf("Sphere radius 1: want 9 tiles, got %d", len(tiles))
	}
	for _, p := range tiles {
		if w.Distance(center, p) > 1 {
			t.Errorf("tile %v is outside radius 1", p)
		}
	}
}

func TestTilesInArea_Cube(t *testing.T) {
	w := newWorld()
	// Corner at (3,5), length 3: x∈[3,5], y∈[3,5] (y decrements from corner), 9 tiles.
	corner := types.Pos{X: 3, Y: 5}
	tiles, err := w.TilesInArea(types.Pos{}, corner, types.AreaSpec{Shape: types.AreaCube, Length: 3})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tiles) != 9 {
		t.Errorf("Cube length 3: want 9 tiles, got %d", len(tiles))
	}
	for _, p := range tiles {
		if p.X < 3 || p.X > 5 || p.Y < 3 || p.Y > 5 {
			t.Errorf("tile %v is outside expected cube bounds [3,5]×[3,5]", p)
		}
	}
}

func TestTilesInArea_Cone(t *testing.T) {
	w := newWorld()
	// East-facing cone: origin (2,5), aim (5,5), length 3.
	// Expected 7 tiles: (3,5),(4,4),(4,5),(4,6),(5,4),(5,5),(5,6)
	origin := types.Pos{X: 2, Y: 5}
	target := types.Pos{X: 5, Y: 5}
	tiles, err := w.TilesInArea(origin, target, types.AreaSpec{Shape: types.AreaCone, Length: 3})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tiles) != 7 {
		t.Errorf("Cone east length 3: want 7 tiles, got %d: %v", len(tiles), tiles)
	}
}

func TestActorsInArea_Sphere(t *testing.T) {
	w := newWorld()
	_ = w.PlaceActor(1, types.Pos{X: 5, Y: 5})
	_ = w.PlaceActor(2, types.Pos{X: 5, Y: 6})
	_ = w.PlaceActor(3, types.Pos{X: 9, Y: 9}) // outside radius
	center := types.Pos{X: 5, Y: 5}
	actors, err := w.ActorsInArea(center, center, types.AreaSpec{Shape: types.AreaSphere, Radius: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(actors) != 2 {
		t.Errorf("ActorsInArea sphere radius 1: want 2 actors, got %d", len(actors))
	}
}
