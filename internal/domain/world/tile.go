package world

import (
	"encoding/binary"
	"hash/fnv"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

func (w *World) UpdateTiles(seed uint64) {
	for pos, tile := range w.Tiles {
		tile.Mask = w.computeTileMask(pos)
		tile.Variant = w.computeTileVariant(seed, pos)
		w.Tiles[pos] = tile
	}
}

func (w *World) computeTileMask(pos types.Pos) int {
	mask := 0
	for i, neighbor := range pos.Adjacent8() {
		if w.IsOpaque(neighbor) {
			mask |= types.TileMasks[i]
		}
	}
	return mask
}

func (w *World) computeTileVariant(seed uint64, p types.Pos) float32 {
	var buf []byte
	buf = binary.LittleEndian.AppendUint64(buf, seed)
	buf = binary.LittleEndian.AppendUint64(buf, uint64(p.X))
	buf = binary.LittleEndian.AppendUint64(buf, uint64(p.Y))
	h := fnv.New64a()
	h.Write(buf)
	return float32(h.Sum64()>>11) / float32(1<<53)
}
