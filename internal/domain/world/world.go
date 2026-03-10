package world

import "github.com/dbd/ShellQuest/internal/domain/types"

type World struct {
	ID            types.AreaID
	Width, Height int

	Opaque  map[types.Pos]struct{}
	Blocked map[types.Pos]struct{}

	ActorPos map[types.ActorID]types.Pos
	Occupant map[types.Pos]types.ActorID
}

func New(id types.AreaID, width, height int) *World {
	return &World{
		ID:       id,
		Width:    width,
		Height:   height,
		Opaque:   make(map[types.Pos]struct{}),
		Blocked:  make(map[types.Pos]struct{}),
		ActorPos: make(map[types.ActorID]types.Pos),
		Occupant: make(map[types.Pos]types.ActorID),
	}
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
