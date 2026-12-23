package area

import (
	"encoding/binary"
	"hash/fnv"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

type Tile struct {
	Pos     types.Pos
	Type    types.TileType
	Mask    int
	Variant float32
	Opaque  bool
	Blocked bool
}

func (ar *Area) UpdateTiles(seed uint64) {
	for pos, tile := range ar.Tiles {
		tile.Mask = ar.computeTileMask(pos)
		tile.Variant = ar.computeTileVariant(seed, pos)
		ar.Tiles[pos] = tile
	}
}

func (ar *Area) computeTileMask(pos types.Pos) int {
	mask := 0
	for i, neighbor := range pos.Adjacent8() {
		if ar.IsOpaque(neighbor) {
			mask |= types.TileMasks[i]
		}
	}
	return mask
}

func (ar *Area) computeTileVariant(seed uint64, p types.Pos) float32 {
	var buf []byte
	buf = binary.LittleEndian.AppendUint64(buf, seed)
	buf = binary.LittleEndian.AppendUint64(buf, uint64(p.X))
	buf = binary.LittleEndian.AppendUint64(buf, uint64(p.Y))
	h := fnv.New64a()
	h.Write(buf)
	return float32(h.Sum64()>>11) / float32(1<<53)
}

func (ar *Area) SetWall(p types.Pos) {
	ar.Tiles[p] = Tile{
		Pos:     p,
		Type:    types.TileWall,
		Blocked: true,
		Opaque:  true,
	}
}

func (ar *Area) Bounds() (height, width int) {
	return ar.Height, ar.Width
}

func (ar *Area) SetFloor(p types.Pos) {
	ar.Tiles[p] = Tile{
		Pos:     p,
		Type:    types.TileFloor,
		Blocked: false,
		Opaque:  false,
	}
}

func (ar *Area) SetVoid(p types.Pos) {
	ar.Tiles[p] = Tile{
		Pos:     p,
		Type:    types.TileVoid,
		Blocked: false,
		Opaque:  false,
	}
}

func (ar *Area) ClearTile(p types.Pos) {
	ar.Tiles[p] = Tile{
		Pos:     p,
		Type:    types.TileUnknown,
		Blocked: false,
		Opaque:  false,
	}
}
