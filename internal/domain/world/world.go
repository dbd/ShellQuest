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

	Tiles map[types.Pos]types.Tile

	ActorPos map[types.ActorID]types.Pos
	Occupant map[types.Pos]types.ActorID

	Spaces []Space
}

func New(width, height int) *World {
	tiles := make(map[types.Pos]types.Tile)
	for y := range height {
		for x := range width {
			p := types.Pos{X: x, Y: y}
			tiles[p] = types.Tile{Pos: p, Type: types.TileFloor}
		}
	}
	return &World{
		ID:       types.NewAreaID(),
		Width:    width,
		Height:   height,
		Tiles:    tiles,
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
	w.Tiles[p] = types.Tile{
		Pos:     p,
		Type:    types.TileWall,
		Blocked: true,
		Opaque:  true,
	}
}

func (w *World) Bounds() (height, width int) {
	return w.Height, w.Width
}

func (w *World) SetFloor(p types.Pos) {
	w.Tiles[p] = types.Tile{
		Pos:     p,
		Type:    types.TileFloor,
		Blocked: false,
		Opaque:  false,
	}
}

func (w *World) SetVoid(p types.Pos) {
	w.Tiles[p] = types.Tile{
		Pos:     p,
		Type:    types.TileVoid,
		Blocked: false,
		Opaque:  false,
	}
}

func (w *World) ClearTile(p types.Pos) {
	w.Tiles[p] = types.Tile{
		Pos:     p,
		Type:    types.TileUnknown,
		Blocked: false,
		Opaque:  false,
	}
}
