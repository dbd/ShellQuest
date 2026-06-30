package tui

import (
	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

var (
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
		{Type: types.TileWall, Mask: types.MaskN}: "║",
		{Type: types.TileWall, Mask: types.MaskE}: "═",
		{Type: types.TileWall, Mask: types.MaskS}: "║",
		{Type: types.TileWall, Mask: types.MaskW}: "═",
		// straight lines
		{Type: types.TileWall, Mask: types.MaskN | types.MaskS}: "║",
		{Type: types.TileWall, Mask: types.MaskE | types.MaskW}: "═",
		// corners
		{Type: types.TileWall, Mask: types.MaskN | types.MaskE}: "╚",
		{Type: types.TileWall, Mask: types.MaskE | types.MaskS}: "╔",
		{Type: types.TileWall, Mask: types.MaskS | types.MaskW}: "╗",
		{Type: types.TileWall, Mask: types.MaskW | types.MaskN}: "╝",
		// T-junctions
		{Type: types.TileWall, Mask: types.MaskN | types.MaskE | types.MaskS}: "╠",
		{Type: types.TileWall, Mask: types.MaskE | types.MaskS | types.MaskW}: "╦",
		{Type: types.TileWall, Mask: types.MaskS | types.MaskW | types.MaskN}: "╣",
		{Type: types.TileWall, Mask: types.MaskW | types.MaskN | types.MaskE}: "╩",
		// all 4 cardinals — diagonal bits select inner corner or cross
		{Type: types.TileWall, Mask: types.MaskN | types.MaskE | types.MaskS | types.MaskW}:                                                             "╬",
		{Type: types.TileWall, Mask: types.MaskN | types.MaskE | types.MaskS | types.MaskW | types.MaskNW}:                                              "╬",
		{Type: types.TileWall, Mask: types.MaskN | types.MaskE | types.MaskS | types.MaskW | types.MaskNE}:                                              "╬",
		{Type: types.TileWall, Mask: types.MaskN | types.MaskE | types.MaskS | types.MaskW | types.MaskSW}:                                              "╬",
		{Type: types.TileWall, Mask: types.MaskN | types.MaskE | types.MaskS | types.MaskW | types.MaskSE}:                                              "╬",
		{Type: types.TileWall, Mask: types.MaskN | types.MaskE | types.MaskS | types.MaskW | types.MaskNW | types.MaskNE}:                               "╦",
		{Type: types.TileWall, Mask: types.MaskN | types.MaskE | types.MaskS | types.MaskW | types.MaskNW | types.MaskSW}:                               "╠",
		{Type: types.TileWall, Mask: types.MaskN | types.MaskE | types.MaskS | types.MaskW | types.MaskNW | types.MaskSE}:                               "╬",
		{Type: types.TileWall, Mask: types.MaskN | types.MaskE | types.MaskS | types.MaskW | types.MaskNE | types.MaskSW}:                               "╬",
		{Type: types.TileWall, Mask: types.MaskN | types.MaskE | types.MaskS | types.MaskW | types.MaskNE | types.MaskSE}:                               "╣",
		{Type: types.TileWall, Mask: types.MaskN | types.MaskE | types.MaskS | types.MaskW | types.MaskSW | types.MaskSE}:                               "╩",
		{Type: types.TileWall, Mask: types.MaskN | types.MaskE | types.MaskS | types.MaskW | types.MaskNW | types.MaskNE | types.MaskSW}:                "╔",
		{Type: types.TileWall, Mask: types.MaskN | types.MaskE | types.MaskS | types.MaskW | types.MaskNW | types.MaskNE | types.MaskSE}:                "╗",
		{Type: types.TileWall, Mask: types.MaskN | types.MaskE | types.MaskS | types.MaskW | types.MaskNW | types.MaskSW | types.MaskSE}:                "╚",
		{Type: types.TileWall, Mask: types.MaskN | types.MaskE | types.MaskS | types.MaskW | types.MaskNE | types.MaskSW | types.MaskSE}:                "╝",
		{Type: types.TileWall, Mask: types.MaskN | types.MaskE | types.MaskS | types.MaskW | types.MaskNW | types.MaskNE | types.MaskSW | types.MaskSE}: "╬",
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
	af := client.ActorFrame{}
	ok := false
	if af, ok = ctx.frame.ActorMap[actorId]; !ok {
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
