package ebit

import (
	"github.com/dbd/ShellQuest/internal/client"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

var (
	BaseTiles = map[types.TileType]Sprite{
		types.TileFloor:  dungeonDef.Floor,
		types.TileGround: dungeonDef.Floor,
		types.TileVoid:   dungeonDef.Floor,
	}

	// WallTiles maps a TileKey{TileWall, mask} to a box-drawing character.
	// Non-all-cardinal keys use only cardinal bits; all-4-cardinal keys use the
	// full 8-bit mask so diagonal openings select the correct inner corner.
	WallTiles = map[types.TileKey]Sprite{
		// single direction
		{Type: types.TileWall, Mask: types.MaskN}: dungeonDef.Wall,
		{Type: types.TileWall, Mask: types.MaskE}: dungeonDef.Wall,
		{Type: types.TileWall, Mask: types.MaskS}: dungeonDef.Wall,
		{Type: types.TileWall, Mask: types.MaskW}: dungeonDef.Wall,
	}

	SpeciesTiles = map[types.SpeciesKey]Sprite{
		types.SpeciesGoblin: charsDef.Enemy,
	}
	PlayerTiles = map[string]Sprite{
		"dead":     charsDef.Dead,
		"isPlayer": charsDef.Player,
	}
)

func baseTileForPos(ctx RenderCtx, pos types.Pos) Sprite {
	tile := ctx.frame.Map.World.Tiles[pos]
	if tile.Type != types.TileWall {
		if s, ok := BaseTiles[tile.Type]; ok {
			return s
		}
		return dungeonDef.Floor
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
	if tile.Mask&types.MaskS == 0 {
		return dungeonDef.Wall
	}
	return dungeonDef.Top
}

func actorTileForPos(ctx RenderCtx, actorId types.ActorID) Sprite {
	af := client.ActorFrame{}
	ok := false
	if af, ok = ctx.frame.ActorMap[actorId]; !ok {
		return charsDef.Dead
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
	return charsDef.Dead
}
