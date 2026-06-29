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
	// Starts in the top left corner and goes clockwise, this
	// is the same pattern as Pos.Adjacent8
	MaskNW = 1 << iota
	MaskN
	MaskNE
	MaskE
	MaskSE
	MaskS
	MaskSW
	MaskW
)
