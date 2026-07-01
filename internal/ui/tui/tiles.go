package tui

import (
	"github.com/dbd/ShellQuest/internal/domain/types"
)

var (
	mN  = types.MaskN
	mE  = types.MaskE
	mS  = types.MaskS
	mW  = types.MaskW
	mNE = types.MaskNE
	mNW = types.MaskNW
	mSE = types.MaskSE
	mSW = types.MaskSW

	BaseTiles = map[types.TileType]string{
		types.TileFloor:  "·",
		types.TileGround: "·",
		types.TileVoid:   " ",
	}

	// WallTiles maps a TileKey{TileWall, mask} to a box-drawing character.
	// Non-all-cardinal keys use only cardinal bits; all-4-cardinal keys use the
	// full 8-bit mask so diagonal openings select the correct inner corner.
	WallTiles = map[types.TileKey]string{
		// single direction
		{Type: types.TileWall, Mask: mN}: "║",
		{Type: types.TileWall, Mask: mE}: "═",
		{Type: types.TileWall, Mask: mS}: "║",
		{Type: types.TileWall, Mask: mW}: "═",
		// straight lines
		{Type: types.TileWall, Mask: mN | mS}: "║",
		{Type: types.TileWall, Mask: mE | mW}: "═",
		// corners
		{Type: types.TileWall, Mask: mN | mE}: "╚",
		{Type: types.TileWall, Mask: mE | mS}: "╔",
		{Type: types.TileWall, Mask: mS | mW}: "╗",
		{Type: types.TileWall, Mask: mW | mN}: "╝",
		// T-junctions
		{Type: types.TileWall, Mask: mN | mE | mS}: "╠",
		{Type: types.TileWall, Mask: mE | mS | mW}: "╦",
		{Type: types.TileWall, Mask: mS | mW | mN}: "╣",
		{Type: types.TileWall, Mask: mW | mN | mE}: "╩",
		// all 4 cardinals — diagonal bits select inner corner or cross
		{Type: types.TileWall, Mask: mN | mE | mS | mW}:                         "╬",
		{Type: types.TileWall, Mask: mN | mE | mS | mW | mNW}:                   "╬",
		{Type: types.TileWall, Mask: mN | mE | mS | mW | mNE}:                   "╬",
		{Type: types.TileWall, Mask: mN | mE | mS | mW | mSW}:                   "╬",
		{Type: types.TileWall, Mask: mN | mE | mS | mW | mSE}:                   "╬",
		{Type: types.TileWall, Mask: mN | mE | mS | mW | mNW | mNE}:             "╦",
		{Type: types.TileWall, Mask: mN | mE | mS | mW | mNW | mSW}:             "╠",
		{Type: types.TileWall, Mask: mN | mE | mS | mW | mNW | mSE}:             "╬",
		{Type: types.TileWall, Mask: mN | mE | mS | mW | mNE | mSW}:             "╬",
		{Type: types.TileWall, Mask: mN | mE | mS | mW | mNE | mSE}:             "╣",
		{Type: types.TileWall, Mask: mN | mE | mS | mW | mSW | mSE}:             "╩",
		{Type: types.TileWall, Mask: mN | mE | mS | mW | mNW | mNE | mSW}:       "╔",
		{Type: types.TileWall, Mask: mN | mE | mS | mW | mNW | mNE | mSE}:       "╗",
		{Type: types.TileWall, Mask: mN | mE | mS | mW | mNW | mSW | mSE}:       "╚",
		{Type: types.TileWall, Mask: mN | mE | mS | mW | mNE | mSW | mSE}:       "╝",
		{Type: types.TileWall, Mask: mN | mE | mS | mW | mNW | mNE | mSW | mSE}: " ",
	}

	SpeciesTiles = map[types.SpeciesKey]string{
		types.SpeciesGoblin: "G",
	}
	PlayerTiles = map[string]string{
		"dead":     "x",
		"isPlayer": "@",
	}
)

func baseTileForPos(ctx RenderCtx, pos types.Pos) string {
	tile := ctx.frame.Map.World.Tiles[pos]
	if tile.Type != types.TileWall {
		if s, ok := BaseTiles[tile.Type]; ok {
			return s
		}
		return " "
	}
	// For non-all-4-cardinal walls diagonals are irrelevant; strip them so the
	// key matches the cardinal-only entries in WallTiles. For all-4-cardinal
	// walls keep the full mask so diagonal openings select inner corners.
	cmask := tile.Mask & (types.MaskN | types.MaskE | types.MaskS | types.MaskW)
	lookupMask := cmask
	if cmask == types.MaskN|types.MaskE|types.MaskS|types.MaskW {
		lookupMask = tile.Mask
	}
	if s, ok := WallTiles[types.TileKey{Type: tile.Type, Mask: lookupMask}]; ok {
		return s
	}
	return " "
}

func actorTileForPos(ctx RenderCtx, actorId types.ActorID) string {
	af, ok := ctx.frame.ActorMap[actorId]
	if !ok {
		return "?"
	}
	if af.IsPlayerControlled {
		if af.IsDead() {
			return PlayerTiles["dead"]
		}
		return PlayerTiles["isPlayer"]
	}
	if r, ok := SpeciesTiles[af.Species]; ok {
		return r
	}
	return "?"
}
