package world

import "github.com/dbd/ShellQuest/internal/domain/types"

type Space struct {
	ID            int
	Centers       []types.Pos
	WallDistances map[types.Pos]int
	Tiles         []types.Pos
}

type World struct {
	ID            types.AreaID
	Width, Height int

	Opaque  map[types.Pos]struct{}
	Blocked map[types.Pos]struct{}

	ActorPos map[types.ActorID]types.Pos
	Occupant map[types.Pos]types.ActorID

	Spaces []Space
}

func New(width, height int) *World {
	return &World{
		ID:       types.NewAreaID(),
		Width:    width,
		Height:   height,
		Opaque:   make(map[types.Pos]struct{}),
		Blocked:  make(map[types.Pos]struct{}),
		ActorPos: make(map[types.ActorID]types.Pos),
		Occupant: make(map[types.Pos]types.ActorID),
	}
}

func NewSimpleWorld() *World {
	w := New(20, 20)
	for y := range w.Width {
		for x := range w.Height {
			pos := types.Pos{X: x, Y: y}
			switch {
			case x == 0 || x == w.Height-1:
				w.SetWall(pos)
			case y == 0 || y == w.Width-1:
				w.SetWall(pos)
			default:
				w.SetFloor(pos)
			}
		}
	}
	return w
}

func (w *World) SetWall(p types.Pos) {
	w.Opaque[p] = struct{}{}
	w.Blocked[p] = struct{}{}
}

func (w *World) Bounds() (height, width int) {
	return w.Height, w.Width
}

func (w *World) SetFloor(p types.Pos) {
	delete(w.Opaque, p)
	delete(w.Blocked, p)
}

func (w *World) SetVoid(p types.Pos) {
	w.Blocked[p] = struct{}{}
	delete(w.Blocked, p)
}

func (w *World) ClearTile(p types.Pos) {
	delete(w.Opaque, p)
	delete(w.Blocked, p)
}
