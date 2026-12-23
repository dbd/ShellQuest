package area

import "github.com/dbd/ShellQuest/internal/domain/types"

type Space struct {
	ID            int
	Centers       []types.Pos
	WallDistances map[types.Pos]int
	Tiles         []types.Pos
}

type Area struct {
	ID            types.AreaID
	Width, Height int

	Tiles map[types.Pos]Tile

	ActorPos map[types.ActorID]types.Pos
	Occupant map[types.Pos]types.ActorID

	Spaces []Space
}

func New(width, height int) *Area {
	tiles := make(map[types.Pos]Tile)
	for y := range height {
		for x := range width {
			p := types.Pos{X: x, Y: y}
			tiles[p] = Tile{Pos: p, Type: types.TileFloor}
		}
	}
	return &Area{
		ID:       types.NewAreaID(),
		Width:    width,
		Height:   height,
		Tiles:    tiles,
		ActorPos: make(map[types.ActorID]types.Pos),
		Occupant: make(map[types.Pos]types.ActorID),
	}
}

func (ar *Area) Bounds() (height, width int) {
	return ar.Height, ar.Width
}
