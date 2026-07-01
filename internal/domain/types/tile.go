package types

type Tile struct {
	Pos     Pos
	Type    TileType
	Mask    int
	Variant float32
	Opaque  bool
	Blocked bool
}

type TileType string

const (
	TileUnknown TileType = "tile.unknown"
	TileVoid    TileType = "tile.void"
	TileFloor   TileType = "tile.floor"
	TileGround  TileType = "tile.ground"
	TileWall    TileType = "tile.wall"
)

type TileKey struct {
	Type TileType
	Mask int
}

const (
	// Starts in the top left corner and reads row by row, this
	// is the same pattern as Pos.Adjacent8
	MaskNW = 1 << iota
	MaskN
	MaskNE
	MaskW
	MaskE
	MaskSW
	MaskS
	MaskSE

	MaskC = MaskN | MaskE | MaskS | MaskW
	MaskA = MaskC | MaskNW | MaskNE | MaskSW | MaskSE
)

var TileMasks = [8]int{MaskNW, MaskN, MaskNE, MaskW, MaskE, MaskSW, MaskS, MaskSE}
